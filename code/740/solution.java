class Solver {
    static double solve(int n) {
        int size = n + 1;
        double[] dp = new double[size * size];
        dp[n * size] = 1;
        for (int r = n; r > 1; --r) {
            double[] next = new double[size * size];
            for (int pairs = 0; pairs <= r; ++pairs) {
                for (int singles = 0; singles + pairs <= r; ++singles) {
                    double prob = dp[pairs * size + singles];
                    if (prob == 0) continue;
                    for (int own = 0; own <= 2; ++own) {
                        int people = own == 2 ? pairs : (own == 1 ? singles : r - pairs - singles);
                        if (people == 0) continue;
                        int a = pairs - (own == 2 ? 1 : 0);
                        int b = singles - (own == 1 ? 1 : 0);
                        int eligible = 2 * r - own, c = eligible - 2 * a - b;
                        double unit = prob * people / r * 2 / (eligible * (eligible - 1));
                        int index = a * size + b;
                        next[index] += unit * c * (c - 1) / 2;
                        if (b > 0) next[index - 1] += unit * b * c;
                        if (b > 1) next[index - 2] += unit * b * (b - 1) / 2;
                        if (a > 0) {
                            next[index - size + 1] += unit * 2 * a * c;
                            next[index - size] += unit * a * (1 + 2 * b);
                        }
                        if (a > 1) next[index - 2 * size + 2] += unit * 2 * a * (a - 1);
                    }
                }
            }
            dp = next;
        }
        return 1 - dp[0];
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve(100));
    }
}
