class Solver {
    static int solve(int n) {
        final int mod = 1000000007, block = 256;
        int[] values = new int[n+1];
        long[] buf = new long[block];
        for (int t = 0; t*(t+1)/2 <= n; ++t)
            values[t*(t+1)/2] = 1;

        long total = 0;
        for (int lo = 0; lo <= n; lo += block) {
            int hi = Math.min(n+1, lo+block);
            java.util.Arrays.fill(buf, 0);
            // Large square shifts read only completed blocks.
            for (int k = 8; 4*k*k < hi; ++k) {
                int shift = 4*k*k, sign = k%2 == 0 ? -1 : 1;
                for (int j = Math.max(0, shift-lo); j < hi-lo; ++j)
                    buf[j] += sign*values[lo+j-shift];
            }
            for (int i = lo; i < hi; ++i) {
                long acc = buf[i-lo];
                for (int k = 1; k < 8 && 4*k*k <= i; ++k)
                    acc += (k%2 == 0 ? -1 : 1)*values[i-4*k*k];
                long value = (values[i]+2*acc)%mod;
                if (value < 0) value += mod;
                values[i] = (int)value;
                total += value;
            }
        }
        return (int)((total-1)%mod);
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
