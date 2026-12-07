import { $enum } from 'ts-enum-util';
import { Filter, SortField, SortOrder } from './grpc/types';

type URLBase = string | Pick<URL, 'href'>;

function createRouteURL(path: string, base: URLBase): URL {
	return new URL(path, typeof base === 'string' ? base : base.href);
}

export function aboutURL(base: URLBase): URL {
	return createRouteURL('/about', base);
}

export function historyURL(base: URLBase): URL {
	return createRouteURL('/history', base);
}

export function viewURL(base: URLBase, id: number): URL {
	return createRouteURL(`/view/${id}`, base);
}

export function userURL(base: URLBase): URL {
	return createRouteURL('/user', base);
}

export function adminURL(base: URLBase): URL {
	return createRouteURL('/admin', base);
}

export function tagURL(
	base: URLBase,
	options?: {
		user?: string;
		tag?: string;
		filter?: Filter;
		page?: number;
		itemPerPage?: number;
		search?: string;
		sort?: SortField;
		order?: SortOrder;
	}
): URL {
	const output = createRouteURL('/tag', base);
	if (options != null) {
		const { page, filter, search, order, sort } = options;

		if (page != null) {
			output.searchParams.set('page', `${page}`);
		}

		if (filter != null) {
			output.searchParams.set('filter', $enum(Filter).getKeyOrDefault(filter, 'UNKNOWN'));
		}

		if (search != null) {
			output.searchParams.set('search', search);
		}

		if (order != null) {
			output.searchParams.set('order', $enum(SortOrder).getKeyOrDefault(order, 'ASCENDING'));
		}

		if (sort != null) {
			output.searchParams.set('sort', $enum(SortField).getKeyOrDefault(sort, 'NAME'));
		}
	}
	return output;
}

export function browseURL(
	base: URLBase,
	options?: {
		user?: string;
		filter?: Filter;
		item_per_page?: number;
		order?: SortOrder;
		page?: number;
		search?: string;
		sort?: SortField;
		tag?: string;
	}
): URL {
	const output = createRouteURL('/browse', base);

	if (options != null) {
		const { filter, item_per_page, order, page, search, sort, tag } = options;

		if (filter != null) {
			output.searchParams.set('filter', $enum(Filter).getKeyOrDefault(filter, 'UNKNOWN'));
		}
		if (item_per_page != null) {
			output.searchParams.set('item_per_page', `${item_per_page}`);
		}
		if (order != null) {
			output.searchParams.set('order', $enum(SortOrder).getKeyOrDefault(order, 'ASCENDING'));
		}
		if (page != null) {
			output.searchParams.set('page', `${page}`);
		}

		if (search != null) {
			output.searchParams.set('search', search);
		}

		if (sort != null) {
			output.searchParams.set('sort', $enum(SortField).getKeyOrDefault(sort, 'NAME'));
		}

		if (tag != null) {
			output.searchParams.set('tag', tag);
		}
	}

	return output;
}

export function browseTagURL(
	base: URLBase,
	id: number,
	options?: {
		user?: string;
		filter?: Filter;
		item_per_page?: number;
		order?: SortOrder;
		page?: number;
		search?: string;
		sort?: SortField;
	}
): URL {
	const output = createRouteURL(`/tag/browse/${id}`, base);

	if (options != null) {
		const { filter, item_per_page, order, page, search, sort } = options;

		if (filter != null) {
			output.searchParams.set('filter', $enum(Filter).getKeyOrDefault(filter, 'UNKNOWN'));
		}
		if (item_per_page != null) {
			output.searchParams.set('item_per_page', `${item_per_page}`);
		}
		if (order != null) {
			output.searchParams.set('order', $enum(SortOrder).getKeyOrDefault(order, 'ASCENDING'));
		}
		if (page != null) {
			output.searchParams.set('page', `${page}`);
		}

		if (search != null) {
			output.searchParams.set('search', search);
		}

		if (sort != null) {
			output.searchParams.set('sort', $enum(SortField).getKeyOrDefault(sort, 'NAME'));
		}
	}

	return output;
}
