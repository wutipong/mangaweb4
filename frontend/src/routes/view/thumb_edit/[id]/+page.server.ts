import type { PageServerLoad } from './$types';
import variables from '#lib/variables.server.ts';
import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import { ChannelCredentials } from '@grpc/grpc-js';
import { MangaClient } from '#lib/grpc/manga.client.ts';
import { error } from '@sveltejs/kit';

export const prerender = false;

export const load: PageServerLoad = async ({ params, locals }) => {
	const { id } = params;

	const transport = new GrpcTransport({
		host: variables().apiBasePath,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new MangaClient(transport);

	const idValue = parseInt(id);
	if (idValue == 0 || Number.isNaN(idValue)) {
		error(404);
	}

	const call = await client.detail({
		id: idValue,
		user: locals.user.email
	});

	return {
		request: call.request,
		response: call.response
	};
};
