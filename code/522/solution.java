class Solver {
    static final int MOD = 135707531;

    static long power(long x, int exponent) {
        long value = 1;
        while (exponent > 0) {
            if ((exponent&1) != 0) value = value*x%MOD;
            x = x*x%MOD;
            exponent >>= 1;
        }
        return value;
    }

    static long solve(int n) {
        // Keep one fraction for all cycle lengths, starting with the zero-indegree term.
        long num = (long)n*(n-1)%MOD*power(n-2, n-1)%MOD;
        long den = 1, falling = n;
        for (int k = 2; k <= n-2; ++k) {
            falling = falling*(n-k+1)%MOD;
            long term = falling*power(n-k-1, n-k)%MOD;
            num = (num*k + den*term)%MOD;
            den = den*k%MOD;
        }
        return num*power(den, MOD-2)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(12344321));
    }
}
