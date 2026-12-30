class Solver {
    static final int MOD = 1000000007;

    static long power(long a, long e) {
        long result = 1;
        for (; e > 0; e /= 2) {
            if (e%2 == 1) result = result*a%MOD;
            a = a*a%MOD;
        }
        return result;
    }

    static long solve(int k, long n) {
        if (k == 1) return 1;
        long exponent = (n+1)%(MOD-1);
        // Factor out (-1)^(k+1), then scale the j-th partial sum by j! (j-1)!.
        long total = (1-k*((n+1)%MOD))%MOD;
        long den = 1, weight = (long)k*(k-1)%MOD;
        for (long j = 2; j < k; ++j) {
            long ratio = j*(j-1)%MOD;
            total = (total*ratio + weight*(power(j, exponent)-1))%MOD;
            den = den*ratio%MOD;
            weight = (MOD-weight)*(k-j)%MOD*(j-1)%MOD;
        }
        if (k%2 == 0) total = -total;
        return (total+MOD)*power(den, MOD-2)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000, 1000000000000L));
    }
}
