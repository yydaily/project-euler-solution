class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a%b;
            a = b;
            b = r;
        }
        return a;
    }

    static int solve(int m) {
        int[] square = new int[4*m*m+1], part = new int[m+1];
        int[][] g = new int[m+1][m+1];
        for (int i = 1; 2*i*i <= 4*m*m; i++) square[2*i*i] = 1;
        for (int a = 1; a <= m; a++)
            for (int t = 1; t <= m; t++) g[a][t] = gcd(a,t);

        int total = 0;
        for (int a = 1; a <= m; a++) {
            for (int c = a; c <= m; c++) {
                // Twice the interior count is part[b]+part[d]+2.
                for (int t = a; t <= m; t++) part[t] = (a+c)*t-g[a][t]-g[c][t];
                // Keep (a,c) <= (b,d) lexicographically, doubling distinct pairs.
                int ways = (a == c ? 1 : 2)*square[part[a]+part[c]+2];
                for (int d = c+1; d <= m; d++)
                    ways += 4*square[part[a]+part[d]+2];
                for (int b = a+1; b <= m; b++) {
                    ways += 2*square[2*part[b]+2];
                    for (int d = b+1; d <= m; d++)
                        ways += 4*square[part[b]+part[d]+2];
                }
                total += a == c ? ways : 2*ways;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100));
    }
}
