import { BACKEND_URL } from '$app/env/private';
import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import type { RequestHandler } from './$types';
import { ChannelCredentials } from '@grpc/grpc-js';
import { MaintenanceClient } from '#lib/grpc/maintenance.client';

export const GET: RequestHandler = async () => {
	const transport = new GrpcTransport({
		host: BACKEND_URL,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new MaintenanceClient(transport);

	const { response } = await client.purgeCache({});

	return new Response(JSON.stringify({ success: response.isSuccess }));
};
