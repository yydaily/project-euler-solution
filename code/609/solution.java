class Solver {
    static boolean isPrime(java.util.BitSet composite, int x) {
        return x == 2 || (x%2 == 1 && !composite.get(x/2));
    }

    static long solve(int n) {
        // One bit per odd number. Bit zero stands for 1.
        java.util.BitSet composite = new java.util.BitSet(n/2+1);
        composite.set(0);
        for (int p = 3; p*p <= n; p += 2)
            if (isPrime(composite, p))
                for (int i = p*p; i <= n; i += 2*p) composite.set(i/2);

        long[] counts = new long[32];
        int[] chain = new int[32], nonprime = new int[32];
        int first = 2, end = 3;
        while (first <= n) {
            while (end <= n && !isPrime(composite, end)) end += 2;
            int gap = (end <= n ? end : n+1)-first-1;

            // pi(x) only changes when x advances to a prime.
            for (int j = 0; ; ++j) {
                ++chain[j];
                nonprime[j] = isPrime(composite, chain[j]) ? 0 : 1;
                if (nonprime[j] != 0) break;
            }
            int k = 0;
            for (int j = 0; chain[j] != 0; ++j) {
                k += nonprime[j];
                ++counts[k];
                counts[k+1] += gap;
            }
            first = end;
            end += 2;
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
