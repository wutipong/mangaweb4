import type { PageServerLoad } from './$types';
import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import variables from '#lib/variables.server.ts';
import { ChannelCredentials } from '@grpc/grpc-js';
import logger from '#lib/logger.ts';
import { UserClient } from '#lib/grpc/user.client.ts';
import { SystemClient } from '#lib/grpc/system.client.ts';

export const load: PageServerLoad = async ({ locals }) => {
	const transport = new GrpcTransport({
		host: variables().apiBasePath,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new UserClient(transport);
	const userInfo = await client.info({
		user: locals.user.email
	});

	logger.debug(userInfo.request, 'user information request');
	logger.debug(userInfo.response, 'user information response');

	const systemClient = new SystemClient(transport);
	const backendInfo = await systemClient.info({});

	logger.debug(backendInfo.request, 'backend information request');
	logger.debug(backendInfo.response, 'backend information response');

	return { ...userInfo.response, backend: backendInfo.response };
};

export const prerender = false;
