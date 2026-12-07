import { BACKEND_URL } from '$app/env/private';
import { ChannelCredentials } from '@grpc/grpc-js';
import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import { MaintenanceClient } from '#lib/grpc/maintenance.client';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async () => {
	const transport = new GrpcTransport({
		host: BACKEND_URL,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new MaintenanceClient(transport);

	const { response } = await client.populateTags({});

	return new Response(JSON.stringify({ success: response.isSuccess }));
};
