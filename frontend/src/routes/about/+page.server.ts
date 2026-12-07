import type { PageServerLoad } from './$types';
import { BACKEND_URL } from '$app/env/private';
import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import { ChannelCredentials } from '@grpc/grpc-js';
import { SystemClient } from '#lib/grpc/system.client';
import { version } from '$app/env';
import logger from '#lib/logger';

export const load: PageServerLoad = async () => {
	const transport = new GrpcTransport({
		host: BACKEND_URL,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new SystemClient(transport);
	const backendInfo = await client.info({});

	logger.debug(backendInfo.request, 'backend information request');
	logger.debug(backendInfo.response, 'backend information response');

	return { frontend: { version }, backend: backendInfo.response };
};
