class Solver {
    public static void main(String[] args) {
        long[][] counts = new long[10][10];
        for (int first = 1; first <= 9; ++first) counts[0][first] = 1;
        for (int length = 2; length <= 20; ++length) {
            long[][] next = new long[10][10];
            for (int b = 0; b <= 9; ++b) {
                long prefix = 0;
                for (int a = 0; a + b <= 9; ++a) {
                    // All previous digits up to a are valid for c = 9 - b - a.
                    prefix += counts[a][b];
                    next[b][9 - b - a] = prefix;
                }
            }
            counts = next;
        }
        long total = 0;
        for (long[] row : counts) {
            for (long value : row) total += value;
        }
        System.out.println(total);
    }
}
