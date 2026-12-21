class Solver {
    static double[] cost = new double[12];

    static double sum(int n, int limit, int length, int last, int copies,
               int residue, double gap, long ways) {
        // Close this prefix by the unique last frequency with total zero.
        double total = gap == 0 ? 0 : ways*(length+1) / (gap + cost[(n-residue)%n]);
        if (length+1 == limit) return total;
        for (int k = last; k < n; ++k) {
            int count = k == last ? copies+1 : 1;
            total += sum(n, limit, length+1, k, count, (residue+k)%n,
                         gap+cost[k], ways*(length+1)/count);
        }
        return total;
    }

    static double solve(int maxN, int maxM) {
        double total = 0;
        for (int n = 2; n <= maxN; ++n) {
            for (int k = 0; k < n; ++k) cost[k] = 1 - Math.cos(2*Math.PI*k/n);
            total += sum(n, maxM, 0, 0, 0, 0, 0, 1);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(String.format(java.util.Locale.ROOT, "%.12e", solve(12, 12)).replace("e+", "e"));
    }
}
