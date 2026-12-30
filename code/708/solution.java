class Solver {
    static long divisorSum(long n, long[] small) {
        if (n < small.length) return small[(int)n];
        long root = (long)Math.sqrt(n);
        while ((root+1)*(root+1) <= n) ++root;
        while (root*root > n) --root;
        long total = 0;
        for (long i = 1; i <= root; ++i) total += n/i;
        return 2*total-root*root;
    }

    static long visit(long bound, int start, int[] primes, long[] small) {
        long result = divisorSum(bound, small);
        for (int i = start; i < primes.length; ++i) {
            long p = primes[i];
            if (p*p > bound) break;
            // At exponent e >= 2 the local convolution weight is 2^(e-2).
            long weight = 1;
            for (long q = bound/(p*p); q > 0; q /= p) {
                if (q < p) {
                    result += weight*small[(int)q];
                    break;
                }
                result += weight*visit(q, i+1, primes, small);
                weight *= 2;
            }
        }
        return result;
    }

    static long solve(long n) {
        int root = (int)Math.sqrt(n);
        boolean[] composite = new boolean[root+1];
        int count = 0;
        for (int p = 2; p <= root; ++p) {
            if (composite[p]) continue;
            ++count;
            if (p <= root/p)
                for (int j = p*p; j <= root; j += p) composite[j] = true;
        }
        int[] primes = new int[count];
        int pos = 0;
        for (int p = 2; p <= root; ++p)
            if (!composite[p]) primes[pos++] = p;
        int size = Math.min(root, 1000000);
        long[] small = new long[size+1];
        for (int i = 1; i*i <= size; ++i) {
            ++small[i*i];
            for (int j = i*i+i; j <= size; j += i) small[j] += 2;
        }
        for (int i = 1; i <= size; ++i) small[i] += small[i-1];
        return visit(n, 0, primes, small);
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
