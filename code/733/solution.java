class Solver {
    static long solve(int n) {
        final int base = 10000019, mod = 1000000007;
        int[] masks = new int[(base+15)/16];
        int[] prefix = new int[masks.length+1];
        int x = 1;
        for (int i = 0; i < n; ++i) {
            x = x * 153 % base;
            masks[x >> 4] |= 1 << (x & 15);
        }
        for (int i = 0; i < masks.length; ++i)
            prefix[i+1] = prefix[i] + Integer.bitCount(masks[i]);
        int size = prefix[masks.length];

        // Interleave count and sum for lengths one, two and three.
        int[] tree = new int[6 * (size + 1)];
        long[] row = new long[6];
        long total = 0;
        x = 1;
        for (int k = 0; k < n; ++k) {
            x = x * 153 % base;
            int block = x >> 4, lower = (1 << (x & 15)) - 1;
            int r = 1 + prefix[block] + Integer.bitCount(masks[block] & lower);
            for (int j = 0; j < 6; ++j) row[j] = 0;
            for (int i = r - 1; i > 0; i -= i & -i)
                for (int j = 0; j < 6; ++j) row[j] += tree[6 * i + j];
            total = (total + row[5] + x * row[4]) % mod;
            for (int j = 4; j >= 2; j -= 2) {
                row[j] = row[j - 2] % mod;
                row[j + 1] = (row[j - 1] + x * row[j]) % mod;
            }
            row[0] = 1;
            row[1] = x;
            for (int i = r; i <= size; i += i & -i)
                for (int j = 0; j < 6; ++j) {
                    int v = tree[6 * i + j] + (int)row[j];
                    tree[6 * i + j] = v >= mod ? v - mod : v;
                }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
