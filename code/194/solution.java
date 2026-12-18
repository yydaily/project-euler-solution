class Solver {
    static final int MOD = 100_000_000;
    static final int COLOURS = 1984;

    static long visit(int[][] neighbours, int[] assigned, int i, int used) {
        if (i == 7) return 1;
        int blocked = 0;
        for (int j : neighbours[i]) blocked |= 1 << assigned[j];
        long total = 0;
        for (int c = 0; c < used; ++c) {
            if ((blocked & (1 << c)) != 0) continue;
            assigned[i] = c;
            total += visit(neighbours, assigned, i + 1, used);
        }
        // Unused colours are interchangeable until first chosen.
        if (used < COLOURS) {
            assigned[i] = used;
            total += (COLOURS - used) * visit(neighbours, assigned, i + 1, used + 1);
        }
        return total % MOD;
    }

    static long extensions(boolean bottomEdge) {
        // Left endpoints, right endpoints, upper inner, lower inner, centre.
        int[][] neighbours = {{}, {0}, {0}, {2}, {0, 2}, {1, 3}, {4, 5}};
        if (bottomEdge) neighbours[3] = new int[]{1, 2};
        int[] assigned = new int[7];
        assigned[1] = 1;
        return visit(neighbours, assigned, 2, 2);
    }

    public static void main(String[] args) {
        final int a = 25, b = 75;
        // Pascal's rule avoids division modulo a composite number.
        long[] choose = new long[a + 1];
        choose[0] = 1;
        for (int i = 1; i <= a + b; ++i) {
            for (int j = a; j > 0; --j) choose[j] = (choose[j] + choose[j - 1]) % MOD;
        }
        long total = choose[a] * COLOURS * (COLOURS - 1) % MOD;
        long waysA = extensions(true), waysB = extensions(false);
        for (int i = 0; i < a; ++i) total = total * waysA % MOD;
        for (int i = 0; i < b; ++i) total = total * waysB % MOD;
        System.out.printf("%08d%n", total);
    }
}
