import java.util.Locale;
class Solver {
    static double rolls(int n) {
        double[] cost = new double[n], next = new double[n];
        for (int t = 0; t < 32; ++t) {
            for (int x = 1; x < n; ++x)
                next[x] = x + Math.min(cost[5*x%n]/5, cost[6*x%n]/6);
            double[] tmp = cost;
            cost = next;
            next = tmp;
        }
        return cost[1];
    }

    static String solve(int limit) {
        double total = 0;
        for (int n = 2; n <= limit; ++n) total += rolls(n);
        return String.format(Locale.ROOT, "%.6f", total);
    }

    public static void main(String[] args) {
        System.out.println(solve(1000));
    }
}
