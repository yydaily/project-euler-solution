class Solver {
    static double width(double a, double angle) {
        double h = Math.sqrt(1-(a-0.5)*(a-0.5)), v = Math.sqrt(1-a*a);
        double c = Math.cos(angle), s = Math.sin(angle);
        double[] x = {-a, -0.5, 0.5, a, 0};
        double[] y = {h, 0, 0, h, h-v};
        double right = -10, top = 10;
        for (int i = 0; i < 5; ++i) {
            double p = x[i], q = y[i];
            x[i] = c*p-s*q;
            y[i] = s*p+c*q;
            right = Math.max(right, x[i]);
            top = Math.min(top, y[i]);
        }
        double best = 0;
        for (int i = 0; i < 5; ++i) {
            int j = (i+1)%5;
            double u = right-x[i], w = y[i]-top;
            double p = right-x[j], q = y[j]-top;
            best = Math.max(best, Math.min(u, w));
            if ((u-w)*(p-q) < 0)
                best = Math.max(best, (u*q-w*p)/(u-w-p+q));
        }
        return best;
    }

    static double maximize(java.util.function.DoubleUnaryOperator f,
                           double lo, double hi, int parts) {
        double step = (hi-lo)/parts, best = 0;
        double[] values = new double[parts+1];
        for (int i = 0; i <= parts; ++i) {
            values[i] = f.applyAsDouble(lo+i*step);
            best = Math.max(best, values[i]);
        }
        for (int i = 1; i < parts; ++i) {
            if (values[i] < Math.max(values[i-1], values[i+1])) continue;
            double a = lo+(i-1)*step, b = lo+(i+1)*step;
            double r = (Math.sqrt(5.0)-1)/2;
            double u = b-r*(b-a), v = a+r*(b-a);
            double fu = f.applyAsDouble(u), fv = f.applyAsDouble(v);
            for (int j = 0; j < 64; ++j) {
                if (fu < fv) {
                    a = u;
                    u = v;
                    fu = fv;
                    v = a+r*(b-a);
                    fv = f.applyAsDouble(v);
                } else {
                    b = v;
                    v = u;
                    fv = fu;
                    u = b-r*(b-a);
                    fu = f.applyAsDouble(u);
                }
            }
            best = Math.max(best, f.applyAsDouble((a+b)/2));
        }
        return best;
    }

    static double area(double a) {
        double h = Math.sqrt(1-(a-0.5)*(a-0.5)), v = Math.sqrt(1-a*a);
        double w = maximize(t -> width(a, t),
                            0, Math.PI/4, 90);
        w = Math.max(w, h);
        return ((a+0.5)*h-a*v)/(w*w);
    }

    static double solve() {
        return maximize(Solver::area, 0.75, 1, 100);
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve());
    }
}
