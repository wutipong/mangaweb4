import type { PageServerLoad } from './$types';
import variables from '#lib/variables.server.ts';
import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import { ChannelCredentials } from '@grpc/grpc-js';
import { SystemClient } from '#lib/grpc/system.client.ts';
import { version } from '$app/env';
import logger from '#lib/logger.ts';

export const load: PageServerLoad = async () => {
	const transport = new GrpcTransport({
		host: variables().apiBasePath,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new SystemClient(transport);
	const backendInfo = await client.info({});

	logger.debug(backendInfo.request, 'backend information request');
	logger.debug(backendInfo.response, 'backend information response');

	return { frontend: { version }, backend: backendInfo.response };
};
