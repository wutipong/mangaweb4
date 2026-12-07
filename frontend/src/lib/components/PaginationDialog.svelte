<script lang="ts">
	import Icon from 'mdi-svelte';
	import {
		mdiPageNext,
		mdiPageFirst,
		mdiChevronLeft,
		mdiChevronRight,
		mdiPageLast,
		mdiPlus,
		mdiMinus
	} from '@mdi/js';
	import { goto } from '$app/navigation';

	let { currentPage = 0, totalPage = 0, createLink = (_n: number) => {} } = $props();
	let customPage = $derived(currentPage);

	let dialog: HTMLDialogElement;

	export function showModal() {
		dialog.showModal();
	}
</script>

<dialog class="modal modal-bottom" bind:this={dialog}>
	<div class="modal-box mx-auto w-full max-w-160">
		<h3 class="text-lg font-bold">Move to page</h3>
		<div class="flex flex-col py-4">
			<label class="input mt-3 w-full">
				<input
					type="number"
					inputmode="numeric"
					class="input flex-1"
					bind:value={customPage}
					placeholder="page #"
					max={totalPage - 1}
					min={0}
				/>

				<span> /{totalPage}</span>

				<button onclick={() => goto(createLink(customPage))}>
					<div class="ms-2 flex flex-row gap-2">
						<Icon path={mdiPageNext}></Icon>
						<div class="text hidden sm:block">Go</div>
					</div>
				</button>
			</label>
			<div class="join mt-3 grid w-full grid-cols-4">
				<button class="join-item btn flex-none" onclick={() => goto(createLink(0))}>
					<Icon path={mdiPageFirst} />
					<div class="text hidden sm:block">First</div></button
				>
				<button
					class="join-item btn flex-none"
					class:btn-disabled={currentPage - 1 < 0}
					onclick={() => goto(createLink(currentPage - 1))}
				>
					<Icon path={mdiChevronLeft} />
					<div class="text hidden sm:block">Previous</div>
				</button>
				<button
					class="join-item btn flex-none"
					class:btn-disabled={currentPage + 1 > totalPage - 1}
					onclick={() => goto(createLink(currentPage + 1))}
				>
					<Icon path={mdiChevronRight} />
					<div class="text hidden sm:block">Next</div>
				</button>
				<button class="join-item btn" onclick={() => goto(createLink(totalPage - 1))}>
					<Icon path={mdiPageLast} />
					<div class="text hidden sm:block">Last</div>
				</button>
			</div>
		</div>
	</div>
	<form method="dialog" class="modal-backdrop">
		<button>close</button>
	</form>
</dialog>
