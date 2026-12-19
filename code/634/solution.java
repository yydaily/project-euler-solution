class Solver {
    static long root(long n) {
        long x = (long)Math.sqrt(n);
        while (x+1 <= n/(x+1)) ++x;
        while (x > 0 && x > n/x) --x;
        return x;
    }

    static long cube(long n) {
        return n*n*n;
    }

    static long solve(long n) {
        long bound = root(n), total = 0;
        int limit = 0;
        while (cube(limit+1) <= n/4) ++limit;
        int[] mu = new int[limit+1];
        java.util.Arrays.fill(mu, 1);
        boolean[] composite = new boolean[limit+1];
        for (int p = 2; p <= limit; ++p) {
            if (composite[p]) continue;
            if (cube(p) <= bound) --total; // Exclude squares of prime cubes.
            for (int i = p; i <= limit; i += p) {
                composite[i] = true;
                mu[i] = -mu[i];
            }
            if (p <= limit/p)
                for (int i = p*p; i <= limit; i += p*p) mu[i] = 0;
        }
        for (int d = 2; d <= limit; ++d) {
            if (mu[d] == 0) continue;
            long c = cube(d);
            total += root(n/c)-1;
            total -= mu[d]*(bound/c);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(9000000000000000000L));
    }
}
