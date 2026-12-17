class Solver {
    public static void main(String[] args) {
        final int size = 2000;
        int[] history = new int[55], column = new int[size];
        int[] diagonal = new int[2 * size - 1], anti = new int[2 * size - 1];
        int best = -500_000;
        for (int r = 0; r < size; r++) {
            int horizontal = 0;
            for (int c = 0; c < size; c++) {
                int k = r * size + c + 1;
                int slot = (k - 1) % 55;
                // The slot holds s[k-55], 31 slots ahead is s[k-24].
                int value = k <= 55
                    ? (int) ((100003 - 200003L * k + 300007L * k * k * k) % 1_000_000) - 500_000
                    : (history[slot] + history[(slot + 31) % 55] + 1_000_000) % 1_000_000 - 500_000;
                history[slot] = value;

                int d = c - r + size - 1, a = c + r;
                horizontal = Math.max(0, horizontal) + value;
                column[c] = Math.max(0, column[c]) + value;
                diagonal[d] = Math.max(0, diagonal[d]) + value;
                anti[a] = Math.max(0, anti[a]) + value;
                best = Math.max(best, Math.max(horizontal, column[c]));
                best = Math.max(best, Math.max(diagonal[d], anti[a]));
            }
        }
        System.out.println(best);
    }
}
