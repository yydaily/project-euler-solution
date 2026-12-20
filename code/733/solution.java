class Solver {
    static long solve(int n) {
        final int base = 10000019, mod = 1000000007;
        int[] rank = new int[base];
        int x = 1, size = 0;
        for (int i = 0; i < n; ++i) {
            x = x * 153 % base;
            rank[x] = 1;
        }
        for (int i = 0; i < base; ++i)
            if (rank[i] != 0) rank[i] = ++size;

        // Interleave count and sum for lengths one, two and three.
        int[] tree = new int[6 * (size + 1)];
        long[] row = new long[6];
        long total = 0;
        x = 1;
        for (int k = 0; k < n; ++k) {
            x = x * 153 % base;
            for (int j = 0; j < 6; ++j) row[j] = 0;
            for (int i = rank[x] - 1; i > 0; i -= i & -i)
                for (int j = 0; j < 6; ++j) row[j] += tree[6 * i + j];
            total = (total + row[5] + x * row[4]) % mod;
            for (int j = 4; j >= 2; j -= 2) {
                row[j] = row[j - 2] % mod;
                row[j + 1] = (row[j - 1] + x * row[j]) % mod;
            }
            row[0] = 1;
            row[1] = x;
            for (int i = rank[x]; i <= size; i += i & -i)
                for (int j = 0; j < 6; ++j)
                    tree[6 * i + j] = (int) ((tree[6 * i + j] + row[j]) % mod);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
