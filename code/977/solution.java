class Solver {
    static final long MOD = 1000000007;

    static long power(long a, long b) {
        long v = 1;
        while (b > 0) {
            if (b%2 == 1) v = v*a % MOD;
            a = a*a % MOD;
            b /= 2;
        }
        return v;
    }

    static long solve(int n) {
        long total = 0;
        for (int d = 1; d <= n; ++d) {
            long q = (n-1)/d, r = (n-1)%d;
            long a = power(q,d-1-r)*power(q+1,r+1) % MOD;
            total = (total + (1+q*q)%MOD*a) % MOD;
        }
        // Sum j^(d+1) over d*j < n in the other order.
        total = (total + MOD - 2*(n-1)) % MOD;
        for (long j = 2; j < n; ++j) {
            long limit = (n-1)/j;
            long series = (power(j,limit)+MOD-1)*power(j-1,MOD-2) % MOD;
            long term = 2*j*j%MOD * series % MOD;
            total = (total+MOD-term) % MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
