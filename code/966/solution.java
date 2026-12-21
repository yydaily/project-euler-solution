import static java.lang.Math.*;
class Solver {
    static double clipped(double t, double d, double length, double r2) {
        if (r2 <= d*d) return 0;
        double half = sqrt(r2-d*d);
        return max(0.0, min(length, t+half) - max(0.0, t-half)) / length;
    }

    static double correction(double t, double d, double length, double r2) {
        double half = sqrt(max(0.0, r2-d*d));
        double lo = max(-t, -half), hi = min(length-t, half);
        if (lo >= hi) return 0;
        double angle = atan2(hi, d) - atan2(lo, d);
        return (d*(hi-lo) - r2*angle)/2;
    }

    static double area(double a, double b, double c) {
        double u = (b*b+c*c-a*a)/(2*c), v = c-u;
        double h = sqrt(b*b-u*u), r2 = c*h/(2*PI);
        double bottom = 0, top = h, x = 0, y = 0;
        for (int j = 0; j < 40; ++j) {
            y = (bottom+top)/2;
            double lo = 0, hi = c, left = 0, right = 0;
            for (int i = 0; i < 40; ++i) {
                x = (lo+hi)/2;
                left = clipped((u*x+h*y)/b, (h*x-u*y)/b, b, r2);
                right = clipped((v*(c-x)+h*y)/a, (h*(c-x)-v*y)/a, a, r2);
                if (left > right || (left == right && x < u)) lo = x;
                else hi = x;
            }
            if (c*clipped(x, y, c, r2) > u*left + v*right) bottom = y;
            else top = y;
        }
        return c*h/2 + correction(x, y, c, r2)
             + correction((u*x+h*y)/b, (h*x-u*y)/b, b, r2)
             + correction((v*(c-x)+h*y)/a, (h*(c-x)-v*y)/a, a, r2);
    }

    static double solve(int limit) {
        double total = 0;
        for (int a = 1; 3*a <= limit; ++a)
            for (int b = a; a+2*b <= limit; ++b)
                for (int c = b; c < a+b && a+b+c <= limit; ++c)
                    total += area(a, b, c);
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.2f%n", solve(200));
    }
}
