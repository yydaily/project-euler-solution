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
            // minWidth uses the processed prefix. minHeight uses the suffix.
            int[] minWidth = new int[k+1], minHeight = new int[k+1], freq = new int[m+1];
            java.util.Arrays.fill(minWidth, bound+1);
            minWidth[0] = 0;
            for (int[] v : vectors) ++freq[v[1]];
            for (int[] v : vectors) {
                int x = v[0], y = v[1];
                ++seen;
                --freq[y];
                int available = 0;
                for (int h = 1; h <= m && available < k; ++h) {
                    for (int i = 0; i < freq[h] && available < k; ++i) {
                        ++available;
                        minHeight[available] = minHeight[available-1] + h;
                    }
                }
                for (int j = Math.min(k, seen); j >= Math.max(1, k-available); --j) {
                    int low = minWidth[j-1] + x;
                    minWidth[j] = Math.min(minWidth[j], low);
                    int r = k-j, high = bound-r;
                    if (r > 0) high = Math.min(high, (upper/(2*minHeight[r])-r)/2);
                    for (int w = low; w <= high; ++w) {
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
