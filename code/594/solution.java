class Solver {
    static java.util.Map<Long, Long> memo = new java.util.HashMap<>();

    static long count(int word, int blocked, int length) {
        long key = ((long)word << length) | blocked;
        Long saved = memo.get(key);
        if (saved != null) return saved;
        long total = 0;
        int earlier = 0;
        for (int i = 0; i+1 < length; ++i) {
            int pair = (word >> (2*i)) & 15;
            int x = pair & 3, y = pair >> 2;
            if (x <= y) continue;
            int bit = 1 << i;
            if ((blocked & bit) == 0) {
                int delta = (x ^ y) << (2*i);
                int next = word ^ delta ^ (delta << 2);
                // Only neighboring swaps can unblock skipped positions.
                int mask = (blocked | earlier) & ~(bit | (bit >> 1) | (bit << 1));
                total += count(next, mask, length);
            }
            earlier |= bit;
            // A skipped zero cannot move right to unblock this position.
            if (y == 0) break;
        }
        if (earlier == 0) total = 1;
        memo.put(key, total);
        return total;
    }

    static long solve(int a, int b) {
        memo.clear();
        int initial = 0;
        for (int d = 0; d < 4; ++d)
            for (int i = 0; i < (d%2 == 0 ? a : b); ++i)
                initial = 4*initial + d;
        return count(initial, 0, 2*(a+b));
    }

    public static void main(String[] args) {
        System.out.println(solve(4, 2));
    }
}
