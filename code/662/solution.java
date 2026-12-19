class Solver {
    static int offset(int i) {
        return i*(i+1)/2;
    }

    static int solve(int n, int target) {
        var moves = new java.util.ArrayList<int[]>();
        var vertical = new java.util.ArrayList<Integer>();
        int a = 1, b = 2;
        while (a*a <= 2*n*n) {
            if (a <= n) vertical.add(a);
            for (int x = 1; x <= a && x <= n; ++x) {
                int y = (int)Math.sqrt(a*a-x*x);
                if (y <= n && x*x+y*y == a*a)
                    moves.add(new int[]{x, y});
            }
            int next = a+b;
            a = b;
            b = next;
        }

        int[] dp = new int[offset(n+1)];
        long[] row = new long[n+1];
        for (int i = 0; i <= n; ++i) {
            for (int j = 0; j <= i; ++j) row[j] = 0;
            if (i == 0) row[0] = 1;
            for (int[] move : moves) {
                int dx = move[0], dy = move[1];
                if (dx > i || dy > i) continue;
                int x = i-dx, start = offset(x);
                int end = x < i-dy ? x : i-dy;
                for (int y = 0; y <= end; ++y) row[y+dy] += dp[start+y];
                for (int y = end+1; y <= i-dy && y < i; ++y)
                    row[y+dy] += dp[offset(y)+x];
            }
            int start = offset(i);
            for (int j = 0; j <= i; ++j) {
                long value = row[j];
                // On the diagonal the reflected horizontal step also uses this row.
                for (int step : vertical) {
                    if (step > j) break;
                    value += (i == j ? 2 : 1)*dp[start+j-step];
                }
                dp[start+j] = (int)(value%1000000007);
            }
        }
        return dp[offset(n)+target];
    }

    public static void main(String[] args) {
        System.out.println(solve(10000, 10000));
    }
}
