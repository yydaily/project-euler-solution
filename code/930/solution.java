class Solver {
    static double[] cost;
    static long[] weight;
    static int[][] counts;

    static double sum(int n, int limit, int length, int last, int copies,
               double gap, long ways) {
        int[] row = counts[length];
        double total = 0;
        if (length > 0) {
            long factor = ways*weight[length];
            for (int s = 0; s < n; ++s)
                if (row[s] != 0) total += factor*row[s] / (gap + cost[s]);
        }
        if (length+1 == limit) return total;
        int[] next = counts[length+1];
        for (int k = last; k <= n/2; ++k) {
            for (int s = 0; s < n; ++s) {
                next[s] = row[(s+n-k)%n];
                if (2*k != n) next[s] += row[(s+k)%n];
            }
            int count = k == last ? copies+1 : 1;
            total += sum(n, limit, length+1, k, count, gap+cost[k], ways*(length+1)/count);
        }
        return total;
    }

    static double solve(int maxN, int maxM) {
        if (maxN < 2 || maxM < 2) return 0;
        // Sum over all insertions of zero frequencies in the prefix.
        cost = new double[maxN];
        weight = new long[maxM];
        long choose = (maxM+1)*maxM/2;
        for (int r = 0; r < maxM; ++r) {
            weight[r] = (r+1)*choose;
            choose = choose*(maxM-r-1)/(r+3);
        }
        counts = new int[maxM][maxN];
        counts[0][0] = 1;
        double total = 0;
        for (int n = 2; n <= maxN; ++n) {
            for (int k = 0; k < n; ++k)
                cost[k] = 1 - Math.cos(2*Math.PI*Math.min(k,n-k)/n);
            total += sum(n, maxM, 0, 1, 0, 0, 1);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(String.format(java.util.Locale.ROOT, "%.12e", solve(12, 12)).replace("e+", "e"));
    }
}
