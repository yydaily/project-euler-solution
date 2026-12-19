class Solver {
    static long solve(int n) {
        boolean[] composite = new boolean[n+1];
        composite[0] = composite[1] = true;
        for (int p = 2; p*p <= n; ++p)
            if (!composite[p])
                for (int i = p*p; i <= n; i += p) composite[i] = true;
        int size = 0;
        for (int p = 2; p <= n; ++p) if (!composite[p]) ++size;
        int[] primes = new int[size+1], pi = new int[size+1];
        int index = 0;
        for (int p = 2; p <= n; ++p)
            if (!composite[p]) primes[index++] = p;
        primes[size] = n+1;
        for (int i = 1; i <= size; ++i)
            pi[i] = pi[i-1] + (composite[i] ? 0 : 1);

        // The prime and all following composites up to the next prime share a tail.
        long[] counts = new long[32];
        for (int i = 0; i < size; ++i) {
            int gap = primes[i+1]-primes[i]-1, k = 0;
            for (int x = i+1; x > 0; x = pi[x]) {
                if (composite[x]) ++k;
                ++counts[k];
                counts[k+1] += gap;
            }
        }

        final long mod = 1000000007;
        long product = 1;
        for (long c : counts)
            if (c > 0) product = product*(c%mod)%mod;
        return product;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
