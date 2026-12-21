class Solver {
    static double decay(double h) {
        double lo = 0, hi = 1;
        for (int i = 0; i < 60; ++i) {
            double t = (lo+hi)/2;
            if (Math.cosh(7*t/2)*Math.cos(h/2) < -Math.cos(7*h/2)*Math.cosh(t/2)) lo = t;
            else hi = t;
        }
        return (lo+hi)/2;
    }

    static double sector(double a, double b, double c) {
        return a*a*Math.asin(Math.sqrt(b*c/((a+b)*(a+c))));
    }

    static double gap(double a, double b, double c) {
        return Math.sqrt(a*b*c*(a+b+c)) - sector(a,b,c) - sector(b,c,a) - sector(c,a,b);
    }

    static double solve() {
        double pi = Math.acos(-1), lo = pi/4, hi = 4*pi/15;
        for (int i = 0; i < 60; ++i) {
            double h = (lo+hi)/2, t = decay(h);
            if (Math.cosh(4*t)*Math.cos(7*h/2) > Math.cosh(7*t/2)*Math.cos(4*h)) lo = h;
            else hi = h;
        }
        double q = Math.exp(-decay((lo+hi)/2));
        return (gap(1,q,Math.pow(q,8)) + gap(1,Math.pow(q,7),Math.pow(q,8))) / (1-q*q);
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve());
    }
}
