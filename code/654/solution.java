class Solver {
    static final int MOD = 1000000007;

    // Keep only coefficients of the specified parity.
    static long[] section(long[] a, long[] b, int odd) {
        return section(a, b, odd, false);
    }

    static long[] section(long[] a, long[] b, int odd, boolean symmetric) {
        int n = a.length;
        long[] out = new long[n];
        for (int i = 0; i < n; ++i) {
            int target = 2*i+odd;
            long total = 0;
            int first = target < n ? 0 : target-n+1;
            int end = symmetric ? i : (target < n ? target+1 : n);
            for (int j = first; j < end; ++j) {
                total += a[j]*b[target-j];
                if (j%8 == 7) total %= MOD;
            }
            // Off-diagonal terms in the even coefficients of Q(z) Q(-z) occur twice.
            if (symmetric) total = 2*(total%MOD) + a[i]*b[i];
            out[i] = (total%MOD+MOD)%MOD;
        }
        return out;
    }

    static long solve(int n, long m) {
        int d = n-1;
        long[] prev = new long[n], curr = new long[n];
        prev[0] = curr[0] = 1;
        curr[1] = MOD-1;
        if (d%2 == 0) curr[2] = MOD-1;
        for (int degree = d%2 == 1 ? 3 : 4; degree <= d; degree += 2) {
            for (int i = 0; i <= degree; ++i) {
                long shifted = i >= 2 ? curr[i-2] : 0;
                prev[i] = (2*curr[i]-shifted-prev[i]+2*MOD)%MOD;
            }
            long[] temp = prev; prev = curr; curr = temp;
        }
        for (long k = m+1; k > 0; k /= 2) {
            if (k < curr.length-1) {
                curr = java.util.Arrays.copyOf(curr, (int)k+1);
                prev = java.util.Arrays.copyOf(prev, (int)k+1);
            }
            long[] neg = curr.clone();
            for (int i = 1; i < curr.length; i += 2) neg[i] = -neg[i];
            prev = section(prev, neg, (int)(k%2));
            curr = section(curr, neg, 0, true);
        }
        return prev[0];
    }

    public static void main(String[] args) {
        System.out.println(solve(5000, 1000000000000L));
    }
}
