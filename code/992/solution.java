class Solver {
    static final long MOD = 987898789;

    static long journeys(int n, int k) {
        int limit = n+k;
        long[] fact = new long[limit+1], inv = new long[limit+1];
        fact[0] = 1;
        for (int i = 1; i <= limit; ++i) fact[i] = fact[i-1]*i % MOD;
        long x = fact[limit], v = 1;
        for (long e = MOD-2; e > 0; e /= 2) {
            if (e%2 == 1) v = v*x % MOD;
            x = x*x % MOD;
        }
        inv[limit] = v;
        for (int i = limit; i > 0; --i) inv[i-1] = inv[i]*i % MOD;
        long total = 0;
        for (int end = 0; end <= n; ++end) {
            int left = 0, arrivals = 1;
            long ways = 1;
            for (int i = 0; i < n; ++i) {
                int back = k+i-arrivals;
                int right = back + (i < end ? 1 : 0);
                int a = left - (i > end ? 1 : 0);
                int b = right - (i < end ? 1 : 0);
                if (a < 0 || b < 0) {
                    ways = 0;
                    break;
                }
                ways = ways*fact[a+b] % MOD * inv[a] % MOD * inv[b] % MOD;
                left = back;
                arrivals = right;
            }
            total += ways;
        }
        return total % MOD;
    }

    static long solve() {
        long total = 0;
        for (int k = 1; k <= 10000; k *= 10) total += journeys(500,k);
        return total % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
