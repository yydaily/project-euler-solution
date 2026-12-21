class Solver {
    static final long mod = 1000000007;

    static long solve(long p, long q, long r) {
        if (r < 2) return 0;
        long n = p + q, left = r - 2;
        long term = 1, den = 1, sum = 0;
        for (long i = 1; i <= n; ++i) {
            term = term * (left + i) % mod;
            den = den * i % mod;
        }
        for (long k = 1; k <= p && k <= q; ++k) {
            sum = (sum + 2 * term) % mod;
            if (left < 2) break;
            long top = n + left;
            long scale = k * top % mod * (top - 1) % mod;
            den = den * scale % mod;
            term = term * left % mod * (left - 1) % mod;
            sum = (sum * scale + term * (n - 2*k)) % mod;
            if (left < 4) break;
            scale = k * (top - 2) % mod * (top - 3) % mod;
            den = den * scale % mod;
            sum = sum * scale % mod;
            term = term * (p - k) % mod * (q - k) % mod;
            term = term * (left - 2) % mod * (left - 3) % mod;
            left -= 4;
        }
        for (long e = mod - 2; e > 0; e /= 2) {
            if (e % 2 == 1) sum = sum * den % mod;
            den = den * den % mod;
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000, 10000000, 100000000));
    }
}
