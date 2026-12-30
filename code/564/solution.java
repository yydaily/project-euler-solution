class Solver {
    static int[] length = new int[51], count = new int[51];
    static double[] fact = new double[101];
    static final double PI = Math.PI;

    static double area(int size) {
        // t is the actual half-angle of the longest edge, including a major arc.
        double longest = length[0], t = 0;
        double angle = count[0]*PI/2;
        for (int i = 1; i < size; ++i)
            angle += count[i]*Math.asin(length[i]/longest);

        if (angle < PI) {
            double lo = PI/2, hi = PI;
            for (int it = 0; it < 50; ++it) {
                t = (lo+hi)/2;
                double x = Math.sin(t)/longest;
                angle = t;
                for (int i = 1; i < size; ++i)
                    angle += count[i]*Math.asin(length[i]*x);
                if (angle < PI) lo = t;
                else hi = t;
            }
            t = (lo+hi)/2;
        } else {
            // The angle sum is increasing and concave here. Newton from below.
            for (int it = 0; it < 50; ++it) {
                double x = Math.sin(t)/longest, slope = 0;
                angle = count[0]*t;
                for (int i = 1; i < size; ++i) {
                    double y = length[i]*x;
                    angle += count[i]*Math.asin(y);
                    slope += count[i]*length[i]/Math.sqrt(1-y*y);
                }
                if (PI-angle <= 1e-14) break;
                t = Math.min(PI/2, t+(PI-angle)/(count[0]+Math.cos(t)*slope/longest));
            }
        }

        double x = Math.sin(t)/longest;
        double value = count[0]*longest*Math.cos(t);
        for (int i = 1; i < size; ++i) {
            double y = length[i]*x;
            value += count[i]*length[i]*Math.sqrt(1-y*y);
        }
        return value/(4*x);
    }

    static double partitions(int extra, int cap, int left, int size) {
        if (extra == 0) {
            length[size] = 1;
            count[size] = left;
            return area(size+1)/fact[left];
        }
        double total = 0;
        for (int d = Math.min(cap, extra); d >= 1; --d) {
            length[size] = d+1;
            for (int t = d == 1 ? extra : 1; t*d <= extra; ++t) {
                count[size] = t;
                total += partitions(extra-d*t, d-1, left-t, size+1)/fact[t];
            }
        }
        return total;
    }

    static double solve(int limit) {
        fact[0] = 1;
        for (int i = 1; i <= 2*limit; ++i) fact[i] = fact[i-1]*i;
        double total = 0;
        for (int n = 3; n <= limit; ++n) {
            double ways = fact[2*n-4]/fact[n-1]/fact[n-3];
            total += partitions(n-3, n-3, n, 0)*fact[n]/ways;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.6f%n", solve(50));
    }
}
