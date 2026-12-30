class Solver {
    static final long MOD = 100000007;

    static long power(long x, long e) {
        long r = 1;
        for (; e > 0; e /= 2) {
            if (e % 2 == 1) r = r * x % MOD;
            x = x * x % MOD;
        }
        return r;
    }

    static long solve(int n) {
        // a first-phase seats, r second-phase seats, k = a+1-r.
        int a = (n + 2) / 3;
        long r = n + 1 - 2 * a, k = 3 * a - n;
        long fact = 1;
        for (int i = 2; i < a; ++i) fact = fact * i % MOD;
        long weight = fact * fact % MOD * fact % MOD * a % MOD * power(2, r) % MOD;
        long denominator = 4 * (k == 2 ? 2 : 1);  // Initially 4*k!, with k <= 2.
        long numerator = 0;
        while (true) {
            long layouts = (4L * a * k + r * (r - 1)) % MOD;
            numerator = (numerator + weight * layouts) % MOD;
            if (r < 2) break;
            // Rescale the entire partial sum to the next common denominator.
            long growth = 4 * (k + 1) * (k + 2) % MOD * (k + 3) % MOD;
            denominator = denominator * growth % MOD;
            numerator = numerator * growth % MOD;
            weight = weight * a % MOD * a % MOD * (a + 1) % MOD;
            ++a;
            r -= 2;
            k += 3;
        }
        return numerator * power(denominator, MOD - 2) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
