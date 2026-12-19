class Solver {
    static final int MOD = 998244353;

    static long triangle(long x) {
        x %= MOD;
        return x*(x+1)/2 % MOD;
    }

    static long solve(long n) {
        int cutoff = n < 10000000 ? (int)n : 10000000;
        int[] small = new int[cutoff+1];
        for (int i = 1; i <= cutoff; ++i) small[i] = i;
        for (int p = 2; p <= cutoff; ++p)
            if (small[p] == p)
                for (int i = p; i <= cutoff; i += p) small[i] -= small[i]/p;
        for (int i = 1; i <= cutoff; ++i) small[i] = (small[i]+small[i-1]) % MOD;

        int last = (int)(n/(cutoff+1));
        long[] large = new long[last+1];
        for (int i = last; i >= 1; --i) {
            long x = n/i, value = triangle(x);
            for (long left = 2; left <= x; ) {
                long q = x/left, right = x/q;
                long prefix = q <= cutoff ? small[(int)q] : large[(int)(i*left)];
                value -= ((right-left+1)%MOD)*prefix % MOD;
                left = right+1;
            }
            large[i] = (value%MOD+MOD)%MOD;
        }

        long total = 0;
        for (long left = 1; left <= n; ) {
            long q = n/left, right = n/q;
            long prefix = q <= cutoff ? small[(int)q] : large[(int)left];
            total += (triangle(right)-triangle(left-1))*prefix % MOD;
            left = right+1;
        }
        return (total%MOD+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000L));
    }
}
