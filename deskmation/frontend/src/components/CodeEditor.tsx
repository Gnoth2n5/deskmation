import { tags } from '@lezer/highlight';
import { useContext, useEffect, useRef, useState } from 'react';
import {
	autocompletion,
	closeBrackets,
	closeBracketsKeymap,
	completeFromList,
	completionStatus,
} from '@codemirror/autocomplete';
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands';
import { javascript, javascriptLanguage } from '@codemirror/lang-javascript';
import {
	bracketMatching,
	HighlightStyle,
	foldGutter,
	indentOnInput,
	syntaxHighlighting,
} from '@codemirror/language';
import { Compartment, EditorState } from '@codemirror/state';
import {
	EditorView,
	drawSelection,
	highlightActiveLine,
	keymap,
	lineNumbers,
} from '@codemirror/view';
import { Maximize2, Minimize2 } from 'lucide-react';
import { t } from '../i18n';
import { getDataFields } from '../editor/dataFields';
import { ExpressionContext, MappingContext } from './ExpressionField';
import { Button } from './ui/Button';

export default function CodeEditor({
	id,
	value,
	onChange,
	'aria-invalid': invalid,
	'aria-describedby': describedBy,
}: {
	id: string;
	value: string;
	onChange: (value: string) => void;
	'aria-invalid'?: boolean;
	'aria-describedby'?: string;
}) {
	const host = useRef<HTMLDivElement>(null);
	const editor = useRef<EditorView | null>(null);
	const latest = useRef({ value, onChange });
	latest.current = { value, onChange };
	const completions = useRef(new Compartment());
	const context = useContext(ExpressionContext);
	const activate = useContext(MappingContext);
	const [expanded, setExpanded] = useState(false);
	useEffect(() => {
		if (!host.current) return;
		const view = new EditorView({
			parent: host.current,
			state: EditorState.create({
				doc: latest.current.value,
				extensions: [
					javascript(),
					lineNumbers(),
					foldGutter(),
					history(),
					drawSelection(),
					highlightActiveLine(),
					bracketMatching(),
					indentOnInput(),
					closeBrackets(),
					autocompletion(),
					syntaxHighlighting(
						HighlightStyle.define([
							{ tag: tags.keyword, color: 'var(--color-purple-300)' },
							{ tag: [tags.string, tags.regexp], color: 'var(--color-emerald-300)' },
							{ tag: [tags.number, tags.bool, tags.null], color: 'var(--color-amber-300)' },
							{
								tag: [tags.definition(tags.variableName), tags.function(tags.variableName)],
								color: 'var(--editor-accent)',
							},
							{ tag: tags.comment, color: 'var(--editor-muted)' },
							{ tag: tags.invalid, color: 'var(--color-rose-300)' },
						]),
					),
					keymap.of([...closeBracketsKeymap, ...defaultKeymap, ...historyKeymap, indentWithTab]),
					completions.current.of([]),
					EditorView.updateListener.of((update) => {
						if (update.docChanged && update.state.doc.toString() !== latest.current.value)
							latest.current.onChange(update.state.doc.toString());
					}),
					EditorView.contentAttributes.of({
						id,
						'aria-label': t('codeEditor.label'),
						'aria-multiline': 'true',
					}),
					EditorView.theme(
						{
							'&': { backgroundColor: 'var(--editor-background)', color: 'var(--editor-text)' },
							'.cm-scroller': { fontFamily: 'var(--font-mono)', overflow: 'auto' },
							'.cm-gutters': {
								backgroundColor: 'var(--editor-surface)',
								color: 'var(--editor-muted)',
								borderColor: 'var(--editor-border)',
							},
							'.cm-cursor': { borderLeftColor: 'var(--editor-text)' },
							'.cm-tooltip': {
								backgroundColor: 'var(--editor-surface)',
								color: 'var(--editor-text)',
								borderColor: 'var(--editor-border)',
							},
						},
						{ dark: true },
					),
				],
			}),
		});
		editor.current = view;
		return () => {
			view.destroy();
			editor.current = null;
		};
	}, [id]);
	useEffect(() => {
		const view = editor.current;
		if (!view) return;
		if (view.state.doc.toString() !== value)
			view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: value } });
		view.contentDOM.setAttribute('aria-invalid', String(!!invalid));
		if (describedBy) view.contentDOM.setAttribute('aria-describedby', describedBy);
		else view.contentDOM.removeAttribute('aria-describedby');
	}, [value, invalid, describedBy]);
	useEffect(() => {
		const labels = [
			'$json',
			'$binary',
			'$input.all()',
			'$input.first().json',
			'$input.item.json',
			'$itemIndex',
			'$workflow',
			'$execution',
			'$vars',
			'$now',
			'$today',
			...getDataFields(context?.items[0]?.json ?? {}).map((field) => field.path),
		];
		editor.current?.dispatch({
			effects: completions.current.reconfigure(
				javascriptLanguage.data.of({ autocomplete: completeFromList(labels) }),
			),
		});
	}, [context]);
	useEffect(() => {
		if (expanded) editor.current?.focus();
		editor.current?.requestMeasure();
	}, [expanded]);
	return (
		<div
			className={`code-editor${expanded ? ' is-expanded' : ''}`}
			onFocusCapture={() =>
				activate({
					id,
					label: t('codeEditor.label'),
					insert: (path) => {
						const view = editor.current;
						if (!view) return;
						view.dispatch(view.state.replaceSelection(path));
						view.focus();
					},
				})
			}
			onKeyDownCapture={(event) => {
				if (
					expanded &&
					event.key === 'Escape' &&
					(!editor.current || !completionStatus(editor.current.state))
				) {
					event.preventDefault();
					event.stopPropagation();
					setExpanded(false);
				}
			}}
		>
			<div className="code-editor-toolbar">
				<span>{t('codeEditor.label')}</span>
				<Button
					variant="ghost"
					size="sm"
					aria-expanded={expanded}
					onClick={() => setExpanded(!expanded)}
				>
					{expanded ? <Minimize2 className="w-4 h-4" /> : <Maximize2 className="w-4 h-4" />}
					{t(expanded ? 'codeEditor.collapse' : 'codeEditor.expand')}
				</Button>
			</div>
			<div className="code-editor-host" ref={host} />
		</div>
	);
}
