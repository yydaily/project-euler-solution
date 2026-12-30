class Solver {
    static long power(long a, long e, long mod) {
        long r = 1;
        for (; e > 0; e >>= 1) {
            if ((e & 1) != 0) r = r * a % mod;
            a = a * a % mod;
        }
        return r;
    }

    static long contribution(int p, int limit, long mod) {
        long square = (long)p * p % mod;
        if (p <= limit / 2) {
            int exponent = 0;
            for (int q = limit / p; q > 0; q /= p) exponent += q;
            square = power(square, exponent, mod);
        }
        return 1 + square;
    }

    public static void main(String[] args) {
        int limit = 100000000;
        long mod = 1000000009;
        long result = contribution(2, limit, mod);
        int root = (int)Math.sqrt(limit);
        boolean[] small = new boolean[root + 1];
        for (int p = 3; p * p <= root; p += 2)
            if (!small[p])
                for (int j = p * p; j <= root; j += 2 * p) small[j] = true;

        int block = Math.max(32768, root);
        boolean[] composite = new boolean[block];
        for (int low = 3; low <= limit; low += 2 * block) {
            int high = Math.min(limit, low + 2 * block - 1);
            java.util.Arrays.fill(composite, false);
            for (int p = 3; p * p <= high; p += 2) {
                if (small[p]) continue;
                int first = Math.max(p * p, (low + p - 1) / p * p);
                if (first % 2 == 0) first += p;
                for (int j = first; j <= high; j += 2 * p)
                    composite[(j - low) / 2] = true;
            }
            for (int p = low; p <= high; p += 2)
                if (!composite[(p - low) / 2])
                    result = result * contribution(p, limit, mod) % mod;
        }
        System.out.println(result);
    }
}
