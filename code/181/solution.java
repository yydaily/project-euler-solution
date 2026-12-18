class Solver {
    public static void main(String[] args) {
        final int black = 60, white = 40;
        long[][] ways = new long[black + 1][white + 1];
        ways[0][0] = 1;
        // Process each nonempty group type once, allowing unlimited copies.
        for (int i = 0; i <= black; ++i) {
            for (int j = 0; j <= white; ++j) {
                if (i == 0 && j == 0) continue;
                for (int b = i; b <= black; ++b) {
                    for (int w = j; w <= white; ++w) {
                        ways[b][w] += ways[b - i][w - j];
                    }
                }
            }
        }
        System.out.println(ways[black][white]);
    }
}
