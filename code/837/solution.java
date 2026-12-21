class Solver {
    static final long mod = 1234567891;

    static long inverse(long x) {
        long y = 1;
        for (long e = mod-2; e > 0; e /= 2) {
            if (e%2 != 0) y = y*x%mod;
            x = x*x%mod;
        }
        return y;
    }

    static long solve(long m, long n) {
        if ((m+n)%2 != 0) return 0;
        if (m > n) return solve(n,m);
        long half = (m+n)/2;
        long prev = 0, curr = 1, falling = 1, factorial = 1;
        for (long k = 0; k < m; ++k) {
            // curr = k! [x^k] (1-x+x^2)^half.
            long next = ((k-half)*curr + k*(2*half-k+1)%mod*prev)%mod;
            prev = curr;
            curr = (next+mod)%mod;
            falling = falling*(2*half-k)%mod;
            factorial = factorial*(k+1)%mod;
        }
        return (falling+2*curr)%mod*inverse(3*factorial%mod)%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(123456789, 987654321));
    }
}
