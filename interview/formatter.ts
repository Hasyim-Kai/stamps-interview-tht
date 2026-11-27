export interface NumberReplacementResult {
	result: boolean,
	replacement: string
}
/**
 * A filter check that decides whether a number should be skipped from the output.
 * Returning `true` means "leave this number out".
 */
export type ExcludeRule = (n: number) => boolean;

/**
 * A rule that replaces a number with a label (like "Foo" or "Bar")
 * whenever `matches(n)` evaluates to `true`.
 */
export type ReplacementRule = (n: number) => NumberReplacementResult;

/**
 * Contract for any number formatter implementation so callers depend on an
 * abstraction rather than a concrete class.
 */
export interface NumberFormatter {
	// Formats a single number, or returns `null` if it should be hidden
	format(n: number): string | null;
	// Formats an entire list of numbers, dropping any hidden ones
	formatList(numbers: readonly number[]): string[];
}
