class Solver {
    static int best(int n) {
        int[][] maps = new int[n + 2][];
        for (int d = 0; d <= n + 1; ++d) {
            int[] block = new int[n + 1];
            for (int t = 0; t + d <= n; ++t) block[t] = t + d;
            for (int k = 0; k < d; ++k) {
                int[] next = new int[n + 1];
                for (int i = 0; i <= n; ++i) next[i] = maps[k][block[i]];
                maps[k] = block;
                block = next;
            }
            int i = 1;
            while (i <= n && block[i] == block[0]) ++i;
            if (i > n) return block[0];
            maps[d] = block;
        }
        throw new AssertionError();
    }

    public static void main(String[] args) {
        long sum = 0;
        for (int n = 1; n <= 1000; ++n) {
            long m = best(n);
            sum += m * m * m;
        }
        System.out.println(sum);
    }
}
