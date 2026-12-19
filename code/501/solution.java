class Solver {
    static long solve(long n) {
        int root = (int)Math.sqrt(n);
        long[] low = new long[root+1], high = new long[root+1];
        int[] primes = new int[root];
        for (int i = 1; i <= root; i++) {
            low[i] = i-1;
            high[i] = n/i-1;
        }
        // Sieve all distinct floor quotients together, largest first.
        int count = 0;
        for (int p = 2; p <= root; p++) {
            if (low[p] == low[p-1]) continue;
            long square = (long)p*p;
            for (int i = 1; i <= root && i <= n/square; i++) {
                long d = (long)i*p;
                high[i] -= (d <= root ? high[(int)d] : low[(int)(n/d)])-count;
            }
            for (int j = root; j >= square; j--) low[j] -= low[j/p]-count;
            primes[count++] = p;
        }

        long total = 0;
        for (int i = 0; i < count; i++) {
            long p = primes[i], cube = p*p*p;
            if (cube > n) break;
            if (cube <= n/p/cube) total++; // p^7
            total += cube <= root ? high[(int)cube] : low[(int)(n/cube)];
            if (p <= n/cube) total--; // p^3 q excludes q = p
            for (int j = i+1; j < count; j++) {
                long q = primes[j], d = p*q;
                if (q > n/d) break;
                long choices = d <= root ? high[(int)d] : low[(int)(n/d)];
                total += choices-j-1; // p < q < r
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
