class Solver {
    static final long MOD = 1000000123;

    // s counts signed choices per digit, first excludes a leading zero.
    static long visit(int digit, int s, int first, int weight) {
        if (digit == 10) {
            long power = s, series = 1, total = 0;
            for (int u = 1; u <= 39; u++) {
                series = series*(1+power)%MOD;
                power = power*power%MOD;
                total += weight*first*series;
            }
            return total%MOD;
        }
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
