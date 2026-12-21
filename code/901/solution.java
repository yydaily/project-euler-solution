class Solver {
    static double solve(int scale) {
        int n = 36 * scale;
        double[] slope = new double[n+1], cost = new double[n+1];
        int head = 0, tail = 0;
        slope[0] = 1;
        for (int i = 1; i <= n; ++i) {
            double x = (double)i / scale;
            while (head < tail && cost[head+1]-cost[head] <= x*(slope[head]-slope[head+1]))
                ++head;
            double value = cost[head] + x*slope[head];
            double s = Math.exp(-x);
            while (head < tail) {
                double a = (value-cost[tail]) * (slope[tail-1]-slope[tail]);
                double b = (cost[tail]-cost[tail-1]) * (slope[tail]-s);
                if (a > b) break;
                --tail;
            }
            ++tail;
            slope[tail] = s;
            cost[tail] = value;
        }
        return cost[tail];
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.9f%n", solve(100000));
    }
}
