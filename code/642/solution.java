class Solver {
    static final int MOD = 1000000000;

    static long solve(long n) {
        int root = (int)Math.sqrt(n);
        while ((long)root*root > n) --root;
        while ((long)(root+1)*(root+1) <= n) ++root;
        int size = root+(int)(n/(root+1));
        long[] values = new long[size+1], sums = new long[size+1];
        for (int i = 1; i <= size; ++i) {
            long v = i <= size-root ? n/i : size-i+1;
            values[i] = v;
            long x = v%(2*MOD);
            sums[i] = (x*(x+1)/2-1+MOD)%MOD;
        }

        int[] primes = new int[root];
        int count = 0;
        for (int p = 2; p <= root; ++p) {
            long before = sums[size+2-p];
            if (sums[size+1-p] == before) continue;
            primes[count++] = p;
            for (int i = 1; values[i] >= (long)p*p; ++i) {
                long q = values[i]/p;
                int j = q > root ? i*p : size+1-(int)q;
                sums[i] = (sums[i]-p*(sums[j]-before)%MOD+MOD)%MOD;
            }
        }

        // Reinsert composites by decreasing smallest prime.
        while (count > 0) {
            int p = primes[--count];
            long before = sums[size+2-p], square = (long)p*p;
            int last = square > root ? (int)(n/square) : size+1-(int)square;
            for (int i = last; i > 0; --i) {
                long q = values[i]/p;
                int j = q > root ? i*p : size+1-(int)q;
                sums[i] = (sums[i]+sums[j]-before+MOD)%MOD;
            }
        }
        return sums[1];
    }

    public static void main(String[] args) {
        System.out.println(solve(201820182018L));
    }
}
