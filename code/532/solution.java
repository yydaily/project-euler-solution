class Solver {
    static double length(int n) {
        final int steps = 4096;
        double h = Math.asin(0.999)/steps;
        double ratio = 1/Math.tan(Math.PI/n);
        double sum = 0;
        for (int i = 0; i <= steps; ++i) {
            int weight = i == 0 || i == steps ? 1 : (i%2 == 0 ? 2 : 4);
            double t = ratio/Math.cos(i*h);
            sum += weight*Math.sqrt(1+t*t);
        }
        return sum*h/3;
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
