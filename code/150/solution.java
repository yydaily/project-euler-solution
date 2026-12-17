class Solver {
    public static void main(String[] args) {
        final int rows = 1000;
        int[][] prefix = new int[rows][];
        long t = 0;
        for (int r = 0; r < rows; r++) {
            prefix[r] = new int[r + 2];
            for (int c = 0; c <= r; c++) {
                t = (615949 * t + 797807) % (1 << 20);
                prefix[r][c + 1] = prefix[r][c] + (int) t - (1 << 19);
            }
        }

        long best = prefix[0][1];
        for (int top = 0; top < rows; top++) {
            // Extend every triangle with this top row by one row at a time.
            long[] totals = new long[top + 1];
            for (int bottom = top; bottom < rows; bottom++) {
                int[] row = prefix[bottom];
                int width = bottom - top + 1;
                for (int c = 0; c <= top; c++) {
                    totals[c] += row[c + width] - row[c];
                    best = Math.min(best, totals[c]);
                }
            }
        }
        System.out.println(best);
    }
}
