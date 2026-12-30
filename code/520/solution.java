class Solver {
    static final long MOD = 1000000123;

    // Only the sum of signs affects the geometric series.
    static long[] buildSeries() {
        long[] sums = new long[21];
        for (int s = -10; s <= 10; s++) {
            long power = s, series = 1;
            for (int u = 1; u <= 39; u++) {
                series = series*(1+power)%MOD;
                power = power*power%MOD;
                sums[s+10] += series;
            }
        }
        return sums;
    }

    static final long[] totals = buildSeries();

    // s counts signed choices per digit, first excludes a leading zero.
    static long visit(int digit, int s, int first, int weight) {
        if (digit == 10) return weight*first*totals[s+10]%MOD;
        int delta = digit == 0 ? 0 : 1;
        long result = visit(digit+1, s+1, first+delta, weight);
        if (digit%2 == 0) {
            result += visit(digit+1, s-1, first-delta, weight);
        } else {
            result -= visit(digit+1, s-1, first-delta, weight);
            result += visit(digit+1, s, first, 2*weight);
        }
        return result%MOD;
    }

    static long solve() {
        long result = (visit(0, 0, 0, 1)+MOD)%MOD;
        for (int i = 0; i < 10; i++) result = (result+result%2*MOD)/2;
        return result;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
