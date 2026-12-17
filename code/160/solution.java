import java.util.Locale;

class Solver {
    static final int MOD = 3125;  // 5^5

    static int power(int base, long exponent) {
        int result = 1;
        while (exponent > 0) {
            if ((exponent & 1) != 0) result = result * base % MOD;
            base = base * base % MOD;
            exponent /= 2;
        }
        return result;
    }

    public static void main(String[] args) {
        int[] prefix = new int[MOD + 1];
        prefix[0] = 1;
        for (int i = 1; i <= MOD; ++i) {
            int factor = i % 5 == 0 ? 1 : i;
            prefix[i] = prefix[i - 1] * factor % MOD;
        }

        int unit = 1;
        long fives = 0;
        for (long n = 1_000_000_000_000L; n > 0; n /= 5) {
            // Each complete block has product -1 modulo 5^5.
            if ((n / MOD) % 2 != 0) unit = MOD - unit;
            unit = unit * prefix[(int) (n % MOD)] % MOD;
            fives += n / 5;
        }

        // The result is divisible by 32. Solve for its quotient modulo 3125.
        int inverseTwo = (MOD + 1) / 2;
        int k = unit * power(inverseTwo, fives + 5) % MOD;
        System.out.printf(Locale.ROOT, "%05d%n", 32 * k);
    }
}
