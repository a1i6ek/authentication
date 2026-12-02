<script lang="ts">
	import { resolve } from '$app/paths';
	import { AuthCard } from '#lib/components/auth/index.js';
	import { Alert, LinkButton, PageTitle } from '#lib/components/ui/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import { supportLinks } from '#lib/utils/legal.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const t = useTranslator();

	const support = $derived(supportLinks(data.organization));
</script>

<!-- Where a blocked user is sent once they have proved who they are. It knows nothing of whose
     account it is, so opening it tells nobody anything. The layout's footer has the support
     details. -->
<PageTitle parts={[t('blocked.head')]} />

<AuthCard
	organization={data.organization}
	title={t('blocked.title')}
	subtitle={t('blocked.subtitle')}
>
	<Alert tone="danger">
		{support.length > 0 ? t('blocked.body_support') : t('blocked.body')}
	</Alert>

	<LinkButton block variant="outline" href={resolve('/(auth)/login')}>
		{t('blocked.sign_in')}
	</LinkButton>
</AuthCard>
