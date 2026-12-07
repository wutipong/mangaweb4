import type { PageServerLoad } from './$types';
import variables from '#lib/variables.server.ts';
import { redirect } from '@sveltejs/kit';
import { browseURL, tagURL } from '#lib/routes.ts';

export const load: PageServerLoad = async ({ url, locals }) => {
	if (!locals.session) {
		redirect(307, '/login');
	}

	switch (variables().homepage) {
		default:
			redirect(307, browseURL(url.origin));

		case 'TAG_LIST':
			redirect(307, tagURL(url.origin));

		case 'BROWSE':
			redirect(307, browseURL(url.origin));
	}
};
