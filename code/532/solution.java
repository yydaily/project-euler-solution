class Solver {
    static double length(int n) {
        final double r = 0.999;
        double c = 1/Math.tan(Math.PI/n);
        double v = r/Math.sqrt(1+c*c-r*r);
        double z = c*v;
        return Math.atan(v) + 0.5*c*Math.log((1+z)/(1-z));
    }

    static double solve() {
        int lo = 2, hi = 4;
        while (length(hi) <= 1000) hi *= 2;
        while (hi-lo > 1) {
            int mid = (lo+hi)/2;
            if (length(mid) > 1000) hi = mid;
            else lo = mid;
        }
        return hi*length(hi);
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.2f%n", solve());
    }
}
