import java.util.Locale;
class Solver {
    static double rolls(int n) {
        long[] five = new long[32], six = new long[32];
        five[0] = six[0] = 1;
        for (int i = 1; i < 32; ++i) {
            five[i] = five[i-1]*5 % n;
            six[i] = six[i-1]*6 % n;
        }
        double[] cost = new double[33];
        for (int t = 31; t >= 0; --t) {
            for (int i = 0; i <= t; ++i) {
                long x = five[i]*six[t-i] % n;
                cost[i] = x + Math.min(cost[i+1]/5, cost[i]/6);
            }
        }
        return cost[0];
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
