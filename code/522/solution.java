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
        // Floors without incoming edges, then isolated proper cycles.
        long total = (long)n*(n-1)%MOD*power(n-2, n-1)%MOD;
        int[] inv = new int[n];
        inv[1] = 1;
        long falling = n;
        for (int k = 2; k <= n-2; ++k) {
            inv[k] = MOD-(int)((long)(MOD/k)*inv[MOD%k]%MOD);
            falling = falling*(n-k+1)%MOD;
            long cycles = falling*inv[k]%MOD;
            total += cycles*power(n-k-1, n-k)%MOD;
        }
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(12344321));
    }
}
