class Solver {
    static final long mod = 1000000007;

    static long inverse(long x) {
        long result = 1;
        for (long e = mod-2; e > 0; e /= 2) {
            if (e % 2 == 1) result = result*x % mod;
            x = x*x % mod;
        }
        return result;
    }

    static long solve(long n) {
        long top = 1, bottom = 1;
        for (long i = 1; i <= n; ++i) {
            top = top*(n+i) % mod;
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
