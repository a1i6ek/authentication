<script lang="ts">
	import { PasswordForm, SessionList, TwoStepPanel } from '#lib/components/account/index.js';
	import { PageHeading, PageTitle, Stack } from '#lib/components/ui/index.js';
	import { useTranslator } from '#lib/i18n/index.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const t = useTranslator();
</script>

<PageTitle parts={[t('security.head'), t('account.nav')]} />

<Stack gap="lg">
	<PageHeading title={t('security.title')} description={t('security.subtitle')} />
	<PasswordForm />
	<!-- Left out where the flow offers no second step and none is set up:
	     there is nothing to do with it. -->
	{#if data.twoStep.offered || data.twoStep.enabled}
		<TwoStepPanel twoStep={data.twoStep} timezone={data.timezone} />
	{/if}
	<SessionList sessions={data.sessions} timezone={data.timezone} />
</Stack>
