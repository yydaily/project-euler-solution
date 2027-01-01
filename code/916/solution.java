class Solver {
    static final long mod = 1000000007;

    static long power(long x, long e) {
        long result = 1;
        for (; e > 0; e /= 2) {
            if (e % 2 == 1) result = result*x % mod;
            x = x*x % mod;
        }
        return result;
    }

    static long inverse(long x) {
        return power(x, mod-2);
    }

    static long solve(long n) {
        long top = power(2, (n+1)/2), bottom = 1;
        for (long i = 1; i <= n/2; ++i) {
            top = top*(2*n+1-2*i) % mod;
            bottom = bottom*i % mod;
        }
        long equal = top*inverse(bottom*(n+1) % mod) % mod;
        long skew = equal*(3*n) % mod * inverse(n+2) % mod;
        return (equal*equal + skew*skew) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
