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

    static long cubeRoot(long n) {
        long x = (long)Math.cbrt(n);
        while (x+1 <= n/(x+1)/(x+1)) ++x;
        while (x > 0 && x > n/x/x) --x;
        return x;
    }

    static long pairs(long n) {
        // At least one coordinate is at most the fifth root of n.
        long total = 0, i = 2;
        for (; cube(i) <= n/i/i; ++i)
            total += root(n/cube(i)) + cubeRoot(n/i/i) - 2;
        return total - (i-2)*(i-2);
    }

    static long solve(long n) {
        long total = 0;
        int limit = (int)cubeRoot(root(n));
        int[] mu = new int[limit+1];
        java.util.Arrays.fill(mu, 1);
        boolean[] composite = new boolean[limit+1];
        for (int p = 2; p <= limit; ++p) {
            if (composite[p]) continue;
            --total; // Exclude squares of prime cubes.
            for (int i = p; i <= limit; i += p) {
                composite[i] = true;
                mu[i] = -mu[i];
            }
            if (p <= limit/p)
                for (int i = p*p; i <= limit; i += p*p) mu[i] = 0;
        }
        for (int k = 1; k <= limit; ++k) {
            if (mu[k] == 0) continue;
            // Combine the t=1 contribution with the cube-multiple count.
            long c = cube(k);
            total += mu[k]*(pairs(n/c/c) - (k > 1 ? 1 : 0));
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(9000000000000000000L));
    }
}
