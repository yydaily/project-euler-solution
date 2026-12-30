class Solver {
    static final int mod = 1000000009;

    static long power(long base, int exponent) {
        long result = 1;
        while (exponent > 0) {
            if ((exponent & 1) != 0) result = result * base % mod;
            base = base * base % mod;
            exponent >>= 1;
        }
        return result;
    }

    public static void main(String[] args) {
        int n = 7500000;
        int[] fact = new int[n + 1], left = new int[n + 1];
        fact[0] = 1;
        for (int i = 1; i <= n; i++) {
            fact[i] = (int) ((long) fact[i - 1] * i % mod);
        }

        long invFact = power(fact[n], mod - 2);
        long invN = power(n, mod - 2);
        left[n] = (int) (power(n, n) * invFact % mod);
        for (int m = n; m > 0; m--) {
            left[m - 1] = (int) ((long) left[m] * m % mod * invN % mod);
        }

        // For fixed j, every block length k uses the same (1-n)^(j-1)/j!.
        long right = power(mod + 1 - n, n - 1) * invFact % mod;
        long invBase = power(mod + 1 - n, mod - 2);
        long total = 0;
        for (int j = n; j >= 1; j--) {
            for (int m = n - j; m >= 0; m -= j) {
                long weight = ((long) (n - 1) * m + (long) n * j) % mod;
                long term = (long) fact[m + j - 1] * left[m] % mod;
                total += term * right % mod * weight % mod;
            }
            right = right * j % mod * invBase % mod;
        }
        System.out.println(total % mod);
    }
}
