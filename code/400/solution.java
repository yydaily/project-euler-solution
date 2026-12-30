class Solver {
    static long winning(int n) {
        if (n <= 1) return 0;
        final long mod = 1000000000000000000L;
        int[] g = new int[n + 1];
        g[1] = 1;
        int size = 2;
        for (int k = 2; k <= n; ++k) {
            g[k] = 1 + (g[k - 1] ^ g[k - 2]);
            while (size <= g[k]) size *= 2;
        }

        // The lowest bit on which target and Grundy value differ never changes.
        if (g[n] == 1) return 0;
        int bit = Integer.lowestOneBit(g[n] ^ 1), stride = 2 * bit;
        size /= stride;
        long[] current = new long[size], below = new long[size], next = new long[size];
        current[0] = 1;
        long total = 0;
        for (int k = n; k >= 2; --k) {
            // Only a zero remainder allows a root cut and borrows on subtraction.
            int skip = g[k] % stride == bit ? 1 : 0;
            if (skip != 0) total = (total + current[0]) % mod;
            int left = g[k - 1] / stride, right = g[k - 2] / stride;
            for (int i = skip; i < size; ++i) {
                if (current[i] == 0) continue;
                int a = (i - skip) ^ right;
                int b = (i - skip) ^ left;
                below[a] = (below[a] + current[i]) % mod;
                next[b] = current[i];
            }
            long[] old = current;
            current = below;
            below = next;
            next = old;
            java.util.Arrays.fill(next, 0);
        }
        if (g[1] % stride == bit) total = (total + current[0]) % mod;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(winning(10000));
    }
}
