class Solver {
    static int solve(int n) {
        long state = 1, height = 0;
        int[][] trolls = new int[n][3];
        for (int i = 0; i < n; ++i) {
            for (int j = 0; j < 3; ++j) {
                trolls[i][j] = (int) (state % 101) + 50;
                state = state * 5 % 1000000007;
            }
            height += trolls[i][0];
            trolls[i][1] += trolls[i][0];
        }
        java.util.Arrays.sort(trolls, java.util.Comparator.comparingInt(a -> a[1]));
        int depth = (int) Math.sqrt(height * height / 2) + 1;
        int slack = (int) height - depth, best = 0;
        int[] dp = new int[slack + 301];
        for (int[] a : trolls) {
            for (int t = slack + a[1]; t >= a[0]; --t) {
                dp[t] = Math.max(dp[t], dp[t - a[0]] + a[2]);
                best = Math.max(best, dp[t]);
            }
        }
        return best;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000));
    }
}
