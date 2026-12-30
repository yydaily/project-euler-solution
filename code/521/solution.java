class Solver {
    static final long MOD = 1000000000;

    static long solve(long n) {
        int root = (int)Math.sqrt(n);
        long[] count = new long[2*root+1], sums = new long[2*root+1];
        for (int i = 1; i <= 2*root; ++i) {
            long x = i <= root ? i : n/(i-root);
            count[i] = x-1;
            long y = x%(2*MOD);
            sums[i] = (y*(y+1)/2-1)%MOD;
        }
        int[] active = new int[root];
        for (int i = 0; i < root; i++) active[i] = i+1;
        int size = root;
        long total = 0;
        for (int p = 2; p <= root; ++p) {
            if (count[p] == count[p-1]) continue;
            long before = count[root+1], square = (long)p*p;
            // Later queries only use denominators free of primes <= p.
            int keep = 0;
            long end = n/square;
            for (int t = 0; t < size && active[t] <= end; ++t) {
                int i = active[t];
                if (i%p == 0) continue;
                active[keep++] = i;
                long d = (long)i*p;
                int j = d <= root ? root+(int)d : (int)(n/d);
                count[root+i] -= count[j]-count[p-1];
                sums[root+i] = (sums[root+i]-p*(sums[j]-sums[p-1]))%MOD;
            }
            size = keep;
            // Each number removed here has least prime factor p.
            total += p*(before-count[root+1]);
            for (int i = root; i >= square; --i) {
                count[i] -= count[i/p]-count[p-1];
                sums[i] = (sums[i]-p*(sums[i/p]-sums[p-1]))%MOD;
            }
        }
        return (total+sums[root+1]+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
