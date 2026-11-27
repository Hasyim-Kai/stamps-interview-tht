import { NumberFormatterImpl } from "./formatter_impl.ts";
import { divisibleBy3, divisibleBy3and5, divisibleBy5, isPrime } from "./rules.ts";


// 1. Build numbers 1..100 in reverse order (100 -> 1)
const numbers = Array.from({ length: 100 }, (_, i) => 100 - i);

// 2. Register rules (new rules can be added here without modifying the formatter)
const formatter = new NumberFormatterImpl(
	[
		isPrime
	],
	[
		divisibleBy3and5,
		divisibleBy5,
		divisibleBy3,
	],
);

// 3. Format and print horizontally
console.log(formatter.formatList(numbers).join(", "));