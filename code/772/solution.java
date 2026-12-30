class Solver {
    static long solve(int k) {
        long total = 2;
        while (total <= k) total *= 2;
        int root = (int) Math.sqrt(k);
        boolean[] base = new boolean[(root+1)/2];
        int[] primes = new int[base.length];
        int count = 0;
        for (int p = 3; p <= root; p += 2) {
            if (base[p/2]) continue;
            primes[count++] = p;
            for (int j = p*p/2; j < base.length; j += p) base[j] = true;
            long power = p;
            while (power*p <= k) power *= p;
            total = total*power % 1000000007;
        }

        // Each surviving odd number above sqrt(k) contributes exactly once.
        int stop = (k+1)/2, block = Math.max(root, 1 << 16);
        boolean[] composite = new boolean[block];
        for (int lo = base.length; lo < stop; lo += block) {
            int hi = Math.min(stop, lo+block);
            java.util.Arrays.fill(composite, 0, hi-lo, false);
            for (int i = 0; i < count; ++i) {
                int p = primes[i];
                if (p*p/2 >= hi) break;
                int first = Math.max(p*p/2-lo, (p/2-lo%p+p)%p);
                for (int j = first; j < hi-lo; j += p) composite[j] = true;
            }
            for (int j = lo; j < hi; ++j)
                if (!composite[j-lo]) total = total*(2*j+1) % 1000000007;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
