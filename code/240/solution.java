class Solver {
    static final int DICE = 20, SIDES = 12, TOP = 10, TARGET = 70;
    static final long[][] choose = new long[DICE + 1][DICE + 1];
    static final long[][][] memo = new long[SIDES + 1][TOP + 1][TARGET + 1];
    static final boolean[][][] seen = new boolean[SIDES + 1][TOP + 1][TARGET + 1];

    static long count(int face, int need, int total) {
        if (total < need || total > face * need) return 0;
        if (seen[face][need][total]) return memo[face][need][total];
        int left = DICE - TOP + need;
        long ways = 0;
        for (int copies = 0; copies <= left; ++copies) {
            if (copies < need) {
                ways += choose[left][copies] * count(face - 1, need - copies, total - copies * face);
            } else if (total == face * need) {
                // All ties at the cutoff are assigned. Other dice are strictly smaller.
                long rest = 1;
                for (int i = copies; i < left; ++i) rest *= face - 1;
                ways += choose[left][copies] * rest;
            } else {
                break;
            }
        }
        seen[face][need][total] = true;
        memo[face][need][total] = ways;
        return ways;
    }

    public static void main(String[] args) {
        for (int n = 0; n <= DICE; ++n) {
            choose[n][0] = choose[n][n] = 1;
            for (int k = 1; k < n; ++k) choose[n][k] = choose[n - 1][k - 1] + choose[n - 1][k];
        }
        System.out.println(count(SIDES, TOP, TARGET));
    }
}
