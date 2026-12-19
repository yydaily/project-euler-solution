class Solver {
    static java.util.Map<Long, Long> memo = new java.util.HashMap<>();

    static long visit(int n, int reach, int row, int cols, int left, int right, long history) {
        // Four bits per column. Only small windows repeat often enough to cache.
        boolean cache = reach <= 6 && row >= reach;
        long key = (history << 4) | row;
        if (cache) {
            Long value = memo.get(key);
            if (value != null) return value;
        }
        int free = ((1 << n)-1) & ~(cols | left | right);
        if (row == n-1) return Integer.bitCount(free);

        // Remove the oldest queen only after checking the current row.
        if (row >= reach) {
            int expired = 1 << (int)((history >> (4*reach-4)) & 15);
            cols ^= expired;
            left ^= expired << reach;
            right ^= expired >> reach;
        }
        long shifted = (history << 4) & ((1L << (4*reach))-1);
        long total = 0;
        while (free != 0) {
            int bit = free & -free;
            free -= bit;
            int col = Integer.numberOfTrailingZeros(bit);
            total += visit(n, reach, row+1, cols | bit, (left | bit) << 1,
                           (right | bit) >> 1, shifted | col);
        }
        if (cache) memo.put(key, total);
        return total;
    }

    static long solve(int n) {
        long total = 1;
        for (int i = 0; i < n; ++i) total *= n; // reach zero
        for (int reach = 1; reach < n; ++reach) {
            memo.clear();
            for (int col = 0; col < (n+1)/2; ++col) {
                int bit = 1 << col, copies = 2*col == n-1 ? 1 : 2;
                total += copies*visit(n, reach, 1, bit, bit << 1, bit >> 1, col);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(14));
    }
}
