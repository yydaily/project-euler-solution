class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static int solve(int n) {
        int m = n / 4, upper = 0;
        for (int i = 1; i <= m; ++i) upper += 2 * (2 * i - 1) * i;
        int bound = (int) Math.sqrt(upper / 2);
        java.util.List<int[]> vectors = new java.util.ArrayList<>();
        for (int x = 1; x <= m && x * (x + 1) / 2 <= bound; ++x) {
            int count = 0;
            for (int y = 1; y <= m; ++y) {
                for (int j = 1; j <= x; ++j)
                    if (gcd(j, y) == 1) ++count;
                if (count > m) break;
                if (gcd(x, y) == 1) vectors.add(new int[]{x, y});
            }
        }
        vectors.sort((a, b) -> Integer.compare(a[1] * b[0], b[1] * a[0]));

        for (int axis = 0; axis <= 1; ++axis) {
            int k = m - axis, seen = 0;
            int[][] dp = new int[k + 1][bound + 1];
            for (int[] row : dp) java.util.Arrays.fill(row, upper);
            dp[0][0] = axis;
            for (int[] v : vectors) {
                int x = v[0], y = v[1];
                ++seen;
                for (int j = Math.min(k, seen); j > 0; --j) {
                    for (int w = j - 1 + x; w <= bound - (k - j); ++w) {
                        int cost = dp[j - 1][w - x] + 2 * ((2 * w - x + axis) * y + axis * x);
                        if (cost < dp[j][w]) dp[j][w] = cost;
                    }
                }
            }
            for (int value : dp[k]) upper = Math.min(upper, value);
        }
        return upper;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000));
    }
}
