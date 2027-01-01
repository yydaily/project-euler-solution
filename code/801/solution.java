class Solver {
    static final long MOD = 993353399;

    static long solve(long lo, long hi) {
        int size = (int)(hi-lo+1), limit = (int)Math.sqrt(hi);
        boolean[] skip = new boolean[size];
        long[] rest = new long[size], f = new long[size];
        java.util.Arrays.fill(f, 1);
        for (int i = 0; i < size; ++i) rest[i] = lo+i-1;
        int root = (int)Math.sqrt(limit);
        int block = Math.max(32768, root);
        boolean[] base = new boolean[root+1], composite = new boolean[block];
        for (int p = 2; p*p <= root; ++p)
            if (!base[p])
                for (int j = p*p; j <= root; j += p) base[j] = true;
        for (int left = 2; left <= limit; left += block) {
            int right = Math.min(limit, left+block-1);
            java.util.Arrays.fill(composite, false);
            for (int q = 2; q*q <= right; ++q) {
                if (base[q]) continue;
                int first = Math.max(q*q, (left+q-1)/q*q);
                for (int j = first; j <= right; j += q) composite[j-left] = true;
            }
            for (int p = left; p <= right; ++p) {
                if (composite[p-left]) continue;
                int offset = (int)((p-lo%p)%p);
                for (int i = offset; i < size; i += p) {
                    if (lo+i > p) skip[i] = true;
                }
                for (int i = (offset+1)%p; i < size; i += p) {
                    if (skip[i] || rest[i] == 0) continue;
                    long phi = p-1, term = 1;
                    while (rest[i]%p == 0) {
                        rest[i] /= p;
                        term = (term*p%MOD*p+phi)%MOD;
                        phi = phi*p%MOD;
                    }
                    f[i] = f[i]*term%MOD;
                }
            }
        }
        long total = 0;
        for (int i = 0; i < size; ++i) {
            if (skip[i] || lo+i < 2) continue;
            long m = (lo+i-1)%MOD;
            if (rest[i] > 1) {
                long q = rest[i]%MOD;
                f[i] = f[i]*((q*q+q-1+MOD)%MOD)%MOD;
            }
            total = (total + m*(m+f[i]))%MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L, 10000000001000000L));
    }
}
