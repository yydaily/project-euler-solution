class Solver {
    static final int N = 15;
    static final int STRIDE = 2 * N + 1;
    static final int[] steps = {1, -1, STRIDE, -STRIDE};
    static int[] board = new int[STRIDE * STRIDE], edges = new int[2 * N], best = new int[1 << N];

    static void subsets(int size, int mask, int count) {
        if (size == 0) {
            best[mask] = Math.max(best[mask], count);
            return;
        }
        subsets(size - 1, mask, count);
        subsets(size - 1, mask | edges[size - 1], count + 1);
    }

    static void walk(int pos, int index, int size) {
        if (index == N) {
            subsets(size, 0, 0);
            return;
        }
        for (int step : steps) {
            int dest = pos + step;
            if (board[dest] >= 0)
                continue;
            int next = size;
            for (int delta : steps) {
                int j = board[dest + delta];
                if (j >= 0 && j < index - 1)
                    edges[next++] = (1 << j) | (1 << index);
            }
            board[dest] = index;
            walk(dest, index + 1, next);
            board[dest] = -1;
        }
    }

    static double average() {
        java.util.Arrays.fill(board, -1);
        int start = STRIDE * STRIDE / 2;
        board[start] = 0;
        // Choose the first turn. Its mirror gives the same edges.
        for (int i = 2; i < N; ++i) {
            board[start + i - 1] = i - 1;
            int turn = start + i - 1 + STRIDE;
            board[turn] = i;
            walk(turn, i + 1, 0);
            board[turn] = -1;
        }

        // Propagate each feasible contact count to all supersets of its H mask.
        for (int bit = 1; bit < (1 << N); bit *= 2)
            for (int mask = 0; mask < (1 << N); ++mask)
                if ((mask & bit) != 0)
                    best[mask] = Math.max(best[mask], best[mask ^ bit]);

        int sum = 0;
        for (int value : best)
            sum += value;
        return (N - 1) / 4.0 + (double) sum / (1 << N);
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.13f%n", average());
    }
}
