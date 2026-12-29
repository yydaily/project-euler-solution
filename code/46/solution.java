class Solver {
    // Only odd numbers >= 3 are queried. Index i represents 2*i + 1.
    private static boolean[] composite = new boolean[0];

    private static boolean isOddPrime(int n) {
        if (n / 2 >= composite.length) {
            composite = new boolean[n];  // Sieve odd numbers below 2*n.
            for (int p = 3; p * p < 2 * n; p += 2) {
                if (composite[p / 2]) {
                    continue;
                }
                for (int i = p * p / 2; i < n; i += p) {
                    composite[i] = true;
                }
            }
        }
        return !composite[n / 2];
    }

    private static boolean isCounterexample(int n) {
        // k = 0 rules out primes. All remainders are odd and at least 3.
        for (int k = 0; 2 * k * k <= n - 3; k++) {
            if (isOddPrime(n - 2 * k * k)) {
                return false;
            }
        }
        return true;
    }

    public static void main(String[] args) {
        for (int n = 9; ; n += 2) {
            if (isCounterexample(n)) {
                System.out.println(n);
                return;
            }
        }
    }
}
