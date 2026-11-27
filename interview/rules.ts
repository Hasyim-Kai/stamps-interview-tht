import type { NumberReplacementResult } from "./formatter.ts";

// Returns true when `n` is a prime number
export function isPrime(n: number): boolean {
    if (n <= 1) return false;
    for (let i = 2; i * i <= n; i++) {
        if (n % i === 0) return false;
    }
    return true;
}

export function divisibleBy3and5(inputNumber: number): NumberReplacementResult {
    return {
        result: inputNumber % 3 === 0 && inputNumber % 5 === 0,
        replacement: "FooBar",
    };
}

export function divisibleBy5(inputNumber: number): NumberReplacementResult {
    return {
        result: inputNumber % 5 === 0,
        replacement: "Bar",
    };
}

export function divisibleBy3(inputNumber: number): NumberReplacementResult {
    return {
        result: inputNumber % 3 === 0,
        replacement: "Foo",
    };
}