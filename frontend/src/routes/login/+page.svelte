<script lang="ts">
	import { authClient } from '#lib/auth';
	import Container from '#lib/components/Container.svelte';
	import Content from '#lib/components/Content.svelte';
	import NavBar from '#lib/components/NavBar.svelte';
	import { mdiLogin } from '@mdi/js';
	import Icon from 'mdi-svelte';

	var { data } = $props();
	$inspect(data);

	async function login() {
		authClient.signIn.social({ provider: data.providerId });
	}
</script>

<svelte:head>
	<title>MangaWeb 4 Login</title>
</svelte:head>

<Container>
	<Content>
		<NavBar><div class="text-xl">Login</div></NavBar>
		<div class="prose mx-auto mt-4 h-screen max-w-5xl">
			<div>
				Welcome to Manga 4. To proceed to the system, please press the button below to begin OpenID
				login process.
			</div>

			<div class="flex justify-center py-4">
				<button class="btn btn-primary" onclick={() => login()}>
					<Icon path={mdiLogin} /> Login
				</button>
			</div>
		</div>
	</Content>
</Container>
