class Solver {
    static final long MOD = 1000000007;

    static long solve(int n) {
        long[] a = new long[n+1], half = new long[n+1], end = new long[n+1];
        long[] divisor = new long[n+1], forest = new long[n+1], inv = new long[n+1];
        a[1] = forest[0] = inv[1] = 1;
        for (int d = 1; d < n; ++d)
            for (int i = d+1; i <= n; ++i)
                a[i] = (a[i]+a[i-d]) % MOD;

        for (int i = 1; i <= n; ++i) {
            if (i > 1) inv[i] = MOD-MOD/i*inv[(int)(MOD%i)]%MOD;
            end[i] = (a[i]+MOD-1)%MOD;
            half[i] = end[i];
            long oriented = 0, fixed = i%2 == 0 ? half[i/2] : 0;
            for (int j = 1; j < i; ++j) {
                half[i] = (half[i]+a[j]*half[i-j])%MOD;
                oriented = (oriented+end[j]*half[i-j])%MOD;
                if (2*j < i) fixed = (fixed+half[j]*a[i-2*j])%MOD;
            }
            long small = 1+(i > 2 ? (i-2)/2 : 0);
            long center = end[i]-(i > 2 ? i-2 : 0);
            long trees = (small+center+(oriented+fixed)*500000004+MOD)%MOD;
            for (int j = i; j <= n; j += i)
                divisor[j] = (divisor[j]+i*trees)%MOD;
            for (int j = 1; j <= i; ++j)
                forest[i] = (forest[i]+divisor[j]*forest[i-j])%MOD;
            forest[i] = forest[i]*inv[i]%MOD;
        }
        return forest[n];
    }

    public static void main(String[] args) {
        System.out.println(solve(2019));
    }
}
