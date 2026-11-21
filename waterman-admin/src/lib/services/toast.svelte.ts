export type ToastVariant = 'success' | 'danger' | 'info';

export interface Toast {
	id: number;
	message: string;
	variant: ToastVariant;
}

class ToastStore {
	toasts = $state<Toast[]>([]);
	#seq = 0;

	show(message: string, variant: ToastVariant = 'success'): void {
		const id = ++this.#seq;
		this.toasts = [...this.toasts, { id, message, variant }];
		setTimeout(() => this.dismiss(id), 4500);
	}

	success(message: string): void {
		this.show(message, 'success');
	}

	error(message: string): void {
		this.show(message, 'danger');
	}

	info(message: string): void {
		this.show(message, 'info');
	}

	dismiss(id: number): void {
		this.toasts = this.toasts.filter((toast) => toast.id !== id);
	}
}

export const toast = new ToastStore();
