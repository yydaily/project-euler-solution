class Solver {
    static double solve() {
        // Conditional medians after normalizing both coordinate ranges.
        double same = 5.0/12;
        double r = (3-Math.sqrt(5.0))/2;
        double extra = 0.25-11*r/12-Math.log(1-r)-Math.log(2.0)/2;
        double different = 1.0/3+2*extra;
        return (same+2*different)/12;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve());
    }
}
