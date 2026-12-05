// A mobile app whose people sign in at the identity provider through the
// system browser (AppAuth: the authorization code flow with PKCE, and no
// client secret, which an app could not keep), and which calls an API with
// their access token.
//
// Its settings are built in: flutter run --dart-define-from-file=config.json
import 'dart:async';
import 'dart:convert';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_appauth/flutter_appauth.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:http/http.dart' as http;

const issuer = String.fromEnvironment('ISSUER');
const clientId = String.fromEnvironment('CLIENT_ID');
const redirectUri = String.fromEnvironment('REDIRECT_URI', defaultValue: 'com.example.ordersflutter:/callback');
const apiAudience = String.fromEnvironment('API_AUDIENCE', defaultValue: 'https://orders.example.com');
const apiScope = String.fromEnvironment('API_SCOPE', defaultValue: 'orders:read');
const apiUrl = String.fromEnvironment('API_URL', defaultValue: 'http://localhost:4000');

/// Plain http only to a development machine; a released app talks https.
final insecure = issuer.startsWith('http://');

void main() => runApp(const MaterialApp(title: 'Orders (Flutter)', home: HomePage()));

class HomePage extends StatefulWidget {
  const HomePage({super.key});

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  final _appAuth = const FlutterAppAuth();
  final _storage = const FlutterSecureStorage();

  String? _accessToken;
  String? _idToken;
  DateTime? _expiry;

  /// The refresh in flight, if any: every caller waits on the same one, so a
  /// rotating refresh token is never sent twice (the provider would take the
  /// second as a stolen token's replay).
  Future<bool>? _refreshing;
  String? _email;
  String _answer = '';
  String _problem = '';
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _restore();
  }

  /// Tokens kept from before, in the Keychain or Keystore.
  Future<void> _restore() async {
    final access = await _storage.read(key: 'access_token');
    final id = await _storage.read(key: 'id_token');
    final expiry = await _storage.read(key: 'expiry');
    if (access == null) return;
    setState(() {
      _accessToken = access;
      _idToken = id;
      _expiry = expiry == null ? null : DateTime.tryParse(expiry);
      _email = _claimsOf(id)['email'] as String?;
    });
    await _callApi();
  }

  Future<void> _signIn() async {
    if (issuer.isEmpty || clientId.isEmpty) {
      setState(() => _problem = 'ISSUER and CLIENT_ID are not set: run with --dart-define-from-file=config.json');
      return;
    }
    setState(() {
      _busy = true;
      _problem = '';
    });
    try {
      // The system browser signs the person in; AppAuth sends PKCE (S256)
      // and exchanges the code itself.
      final result = await _appAuth.authorizeAndExchangeCode(
        AuthorizationTokenRequest(
          clientId,
          redirectUri,
          issuer: issuer,
          // offline_access asks for a refresh token, so signing in lasts
          // past the first access token.
          scopes: ['openid', 'profile', 'email', 'offline_access', apiScope],
          // The API the access token is for (RFC 8707).
          additionalParameters: {'resource': apiAudience},
          allowInsecureConnections: insecure,
        ),
      );
      await _save(result.accessToken, result.refreshToken, result.idToken, result.accessTokenExpirationDateTime);
      setState(() {
        _accessToken = result.accessToken;
        _idToken = result.idToken;
        _expiry = result.accessTokenExpirationDateTime;
        _email = _claimsOf(result.idToken)['email'] as String?;
      });
      await _callApi();
    } on FlutterAppAuthUserCancelledException {
      // The person closed the browser: nothing to say.
    } catch (err) {
      setState(() => _problem = '$err');
    } finally {
      setState(() => _busy = false);
    }
  }

  /// Keeps tokens in the Keychain or Keystore. A rotated refresh token is
  /// saved before it is ever used.
  Future<void> _save(String? access, String? refresh, String? id, DateTime? expiry) async {
    await _storage.write(key: 'access_token', value: access);
    if (refresh != null) await _storage.write(key: 'refresh_token', value: refresh);
    if (id != null) await _storage.write(key: 'id_token', value: id);
    await _storage.write(key: 'expiry', value: expiry?.toIso8601String());
  }

  /// Makes sure the access token is good for a while more, refreshing it
  /// first if not. False when the refresh is refused (revoked, expired or
  /// reused): the person signs in again. Offline, the tokens are kept for a
  /// later try.
  Future<bool> _fresh() {
    final expiry = _expiry;
    if (expiry != null && expiry.isAfter(DateTime.now().add(const Duration(seconds: 30)))) {
      return Future.value(true);
    }
    return _refreshing ??= _refresh().whenComplete(() => _refreshing = null);
  }

  Future<bool> _refresh() async {
    final refresh = await _storage.read(key: 'refresh_token');
    if (refresh == null) return true;
    try {
      final result = await _appAuth.token(TokenRequest(
        clientId,
        redirectUri,
        issuer: issuer,
        refreshToken: refresh,
        grantType: GrantType.refreshToken,
        allowInsecureConnections: insecure,
      ));
      await _save(result.accessToken, result.refreshToken, result.idToken, result.accessTokenExpirationDateTime);
      setState(() {
        _accessToken = result.accessToken;
        _expiry = result.accessTokenExpirationDateTime;
        if (result.idToken != null) _idToken = result.idToken;
      });
      return true;
    } on FlutterAppAuthPlatformException catch (err) {
      if ('${err.platformErrorDetails.error}' == 'invalid_grant') {
        await _forget();
        setState(() => _problem = 'Your sign-in has ended. Sign in again.');
        return false;
      }
      return true; // could not reach the provider: try again later
    }
  }

  /// The API, called with the person's access token.
  Future<void> _callApi() async {
    if (!await _fresh()) return;
    final token = _accessToken;
    if (token == null) return;
    try {
      final res = await http.get(Uri.parse('$apiUrl/api/orders'), headers: {'Authorization': 'Bearer $token'});
      setState(() => _answer = '${res.statusCode}\n${res.body}');
    } catch (err) {
      setState(() => _answer = '$err');
    }
  }

  /// Ends the refresh token at the provider (ending its session does not),
  /// then the provider's session, then forgets the tokens here. Offline, the
  /// tokens are still forgotten here; the access token lives out its few
  /// minutes, and the refresh token its idle lifetime.
  Future<void> _signOut() async {
    await _refreshing;
    await _revoke();
    try {
      if (_idToken != null) {
        await _appAuth.endSession(EndSessionRequest(
          idTokenHint: _idToken,
          postLogoutRedirectUrl: redirectUri,
          issuer: issuer,
          allowInsecureConnections: insecure,
        ));
      }
    } catch (_) {
      // Signed out here whatever the browser did.
    }
    await _forget();
  }

  /// Revokes the refresh token (RFC 7009), as this public client: its ID and
  /// no secret.
  Future<void> _revoke() async {
    final refresh = await _storage.read(key: 'refresh_token');
    if (refresh == null) return;
    try {
      final discovery = await http.get(Uri.parse('$issuer/.well-known/openid-configuration'));
      final endpoint = (jsonDecode(discovery.body) as Map<String, dynamic>)['revocation_endpoint'] as String?;
      if (endpoint == null) return;
      await http.post(Uri.parse(endpoint), body: {
        'token': refresh,
        'token_type_hint': 'refresh_token',
        'client_id': clientId,
      });
    } catch (_) {
      // Offline: the token is forgotten here all the same.
    }
  }

  Future<void> _forget() async {
    await _storage.deleteAll();
    setState(() {
      _accessToken = null;
      _idToken = null;
      _expiry = null;
      _email = null;
      _answer = '';
    });
  }

  /// The claims of an ID token, for showing who signed in: it came straight
  /// from the token endpoint over TLS, so nothing is trusted on it here.
  static Map<String, dynamic> _claimsOf(String? idToken) {
    if (idToken == null) return {};
    final parts = idToken.split('.');
    if (parts.length != 3) return {};
    return jsonDecode(utf8.decode(base64Url.decode(base64Url.normalize(parts[1])))) as Map<String, dynamic>;
  }

  @override
  Widget build(BuildContext context) {
    final signedIn = _accessToken != null;
    return Scaffold(
      appBar: AppBar(title: const Text('Flutter app')),
      body: ListView(
        padding: const EdgeInsets.all(24),
        children: [
          if (signedIn) ...[
            Text('Signed in as ${_email ?? 'someone'}.'),
            const SizedBox(height: 12),
            OutlinedButton(onPressed: _signOut, child: const Text('Sign out')),
            const SizedBox(height: 24),
            Text('GET /api/orders with your access token', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 8),
            Container(
              color: const Color(0xFFF4F4F5),
              padding: const EdgeInsets.all(12),
              child: Text(_answer.isEmpty ? '…' : _answer, style: const TextStyle(fontFamily: 'monospace')),
            ),
            TextButton(onPressed: _callApi, child: const Text('Call it again')),
          ] else
            FilledButton(onPressed: _busy ? null : _signIn, child: const Text('Sign in')),
          if (_problem.isNotEmpty) ...[
            const SizedBox(height: 16),
            Text(_problem, style: const TextStyle(color: Color(0xFFB91C1C))),
          ],
        ],
      ),
    );
  }
}
