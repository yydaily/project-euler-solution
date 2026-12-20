class Solver {
    static long visit(int[] primes, int start, long bound) {
        long total = bound;
        for (int i = start; i < primes.length; ++i) {
            long p = primes[i], cube = p*p*p;
            if (cube > bound) break;
            for (long q = bound/cube; q > 0; q /= p)
                total += visit(primes, i+1, q);
        }
        return total;
    }

    static long solve(long n) {
        int limit = 1;
        while ((long)(limit+1)*(limit+1)*(limit+1) <= n) ++limit;
        boolean[] composite = new boolean[limit+1];
        int[] primes = new int[limit];
        int count = 0;
        for (int p = 2; p <= limit; ++p) {
            if (composite[p]) continue;
            primes[count++] = p;
            if (p <= limit/p)
                for (int j = p*p; j <= limit; j += p) composite[j] = true;
        }
        return visit(java.util.Arrays.copyOf(primes, count), 0, n);
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
