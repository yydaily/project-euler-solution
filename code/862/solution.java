class Solver {
    static long solve(int n) {
        long[][] choose = new long[n+1][n+1];
        for (int i = 0; i <= n; ++i) {
            choose[i][0] = 1;
            for (int j = 1; j <= i; ++j)
                choose[i][j] = choose[i-1][j-1]+choose[i-1][j];
        }
        long[] single = new long[n+1], pairs = new long[n+1];
        single[0] = 1;
        // Add the nonzero digits first, then insert zeros away from the front.
        for (int digit = 1; digit <= 10; ++digit) {
            for (int len = n; len >= 1; --len) {
                int slots = digit == 10 ? len-1 : len;
                for (int add = 1; add <= slots; ++add) {
                    long t = choose[slots][add];
                    pairs[len] += t*t*pairs[len-add]+t*(t-1)/2*single[len-add];
                    single[len] += t*single[len-add];
                }
            }
        }
        return pairs[n];
    }

    public static void main(String[] args) {
        System.out.println(solve(12));
    }
}
