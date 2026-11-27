import type { ExcludeRule, NumberFormatter, ReplacementRule } from "./formatter.ts";

/**
 * Formats numbers using injected exclusion and replacement rules (OCP).
 */
export class NumberFormatterImpl implements NumberFormatter {
	private readonly excludeRules: readonly ExcludeRule[];
	private readonly replacementRules: readonly ReplacementRule[];

	constructor(
		excludeRules: readonly ExcludeRule[],
		replacementRules: readonly ReplacementRule[],
	) {
		this.excludeRules = excludeRules;
		this.replacementRules = replacementRules;
	}

	format(inputNumber: number): string | null {
		// Step 1: Skip numbers matched by any exclusion rule (e.g. prime numbers)
		if (this.excludeRules.some((excludeRule) => excludeRule(inputNumber))) {
			return null;
		}

		// Step 2: Apply the first matching replacement rule, then exit immediately
		for (const rule of this.replacementRules) {
			const { result, replacement } = rule(inputNumber);
			if (result) {
				return replacement;
			}
		}

		return String(inputNumber);
	}

	formatList(numbers: readonly number[]): string[] {
		// Step 3: Format every number and drop excluded (`null`) entries
		const result: string[] = [];
		for (const number of numbers) {
			const formatted = this.format(number);
			if (formatted !== null && formatted !== "") {
				result.push(formatted);
			}
		}
		return result;
	}
}
