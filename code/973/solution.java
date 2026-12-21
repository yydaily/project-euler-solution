class Solver {
    static final long MOD = 1000000007;

    static long solve(int n) {
        long all = 1, sum = 0;
        for (int i = 1; i < n; ++i) all = 2*all % MOD;
        long[] f = new long[n+1];
        for (int b = 1; b <= n; b *= 2) {
            f[0] = 1;
            for (int i = 1; i <= n; ++i) {
                long value = 2*f[i-1];
                if (i >= b) value -= 3*f[i-b];
                if (i > b) value += 2*f[i-b-1];
                if (i == 1) --value;
                if (i == b) ++value;
                if (i == b+1) --value;
                f[i] = (value + 4*MOD) % MOD;
            }
            long odd = (all - f[n] + MOD) * 500000004 % MOD;
            sum = (sum + b*odd) % MOD;
        }
        return (sum + MOD - n%2) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
