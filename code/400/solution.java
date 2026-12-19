class Solver {
    static long winning(int n) {
        final long mod = 1000000000000000000L;
        int[] g = new int[n + 1];
        g[1] = 1;
        int size = 2;
        for (int k = 2; k <= n; ++k) {
            g[k] = 1 + (g[k - 1] ^ g[k - 2]);
            while (size <= g[k]) size *= 2;
        }

        long[] current = new long[size];
        long[] below = new long[size];
        long[] next = new long[size];
        current[1] = 1;
        long total = 0;
        for (int k = n; k >= 2; --k) {
            // Target zero means cutting the root of this subtree.
            total = (total + current[0]) % mod;
            for (int t = 1; t < size; ++t) {
                if (current[t] == 0) continue;
                int a = (t - 1) ^ g[k - 2];
                int b = (t - 1) ^ g[k - 1];
                below[a] = (below[a] + current[t]) % mod;
                next[b] = current[t];
            }
            long[] old = current;
            current = below;
            below = next;
            next = old;
            java.util.Arrays.fill(next, 0);
        }
        return (total + current[0]) % mod;
    }

    public static void main(String[] args) {
        System.out.println(winning(10000));
    }
}
