import { t } from '../../i18n';
import type { ComponentPropsWithRef } from 'react';
import { LoaderCircle } from 'lucide-react';

export interface ButtonProps extends ComponentPropsWithRef<'button'> {
	variant?: 'primary' | 'secondary' | 'danger' | 'ghost';
	size?: 'sm' | 'md' | 'icon';
	loading?: boolean;
}

const variants = {
	primary:
		'border-indigo-600 bg-indigo-600 text-white enabled:hover:border-indigo-500 enabled:hover:bg-indigo-500',
	secondary:
		'border-slate-500 bg-slate-900 text-slate-200 enabled:hover:border-slate-400 enabled:hover:bg-slate-800',
	danger:
		'border-rose-600 bg-rose-600 text-white enabled:hover:border-rose-500 enabled:hover:bg-rose-500',
	ghost:
		'border-transparent bg-transparent text-slate-300 enabled:hover:bg-slate-800 enabled:hover:text-white',
};

const sizes = {
	sm: 'h-8 px-3 text-xs',
	md: 'h-9 px-4 text-sm',
	icon: 'h-8 w-8 p-0',
};

export function Button({
	variant = 'primary',
	size = 'md',
	loading = false,
	disabled = false,
	type = 'button',
	className = '',
	children,
	...props
}: ButtonProps) {
	return (
		<button
			{...props}
			type={type}
			disabled={disabled || loading}
			aria-busy={loading || props['aria-busy']}
			className={`inline-flex shrink-0 items-center justify-center gap-1.5 rounded-lg border font-medium transition-colors enabled:cursor-pointer focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-sky-400 disabled:cursor-not-allowed disabled:opacity-50 ${variants[variant]} ${sizes[size]} ${className}`}
		>
			{loading && (
				<LoaderCircle
					className="h-3.5 w-3.5 animate-spin motion-reduce:animate-none"
					aria-hidden="true"
				/>
			)}
			{(!loading || size !== 'icon') && children}
			{loading && (
				<span className="sr-only" role="status">
					{t('button.loading')}
				</span>
			)}
		</button>
	);
}
