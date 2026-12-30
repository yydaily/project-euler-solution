class Solver {
    static long cubeRoot(long n) {
        long x = (long)Math.cbrt(n);
        while ((x+1)*(x+1)*(x+1) <= n) ++x;
        while (x*x*x > n) --x;
        return x;
    }

    static long cubeSum(long n) {
        // Count a^3*t <= n by fixing each coordinate up to the fourth root.
        long total = 0, i = 1;
        for (; i*i*i*i <= n; ++i)
            total += n/(i*i*i) + cubeRoot(n/i);
        return total - (i-1)*(i-1);
    }

    static long visit(int[] primes, int start, long bound) {
        long total = cubeSum(bound);
        for (int i = start; i < primes.length; ++i) {
            long p = primes[i], fourth = p*p*p*p;
            if (fourth > bound) break;
            long q = bound/fourth;
            total += visit(primes, i+1, q);
            if (q >= p) total += visit(primes, i+1, q/p);
        }
        return total;
    }

    static long solve(long n) {
        int limit = 1;
        while ((long)(limit+1)*(limit+1)*(limit+1)*(limit+1) <= n) ++limit;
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
