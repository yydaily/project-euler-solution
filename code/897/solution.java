class Solver {
    static final int n = 101;
    static class Chains {
        double[] left = new double[n], right = new double[n];
    }

    static double root(double z, double target) {
        double y = 1.5;
        for (int i = 0; i < 10; ++i)
            y -= ((y+z)*(y*y+z*z)-target) / ((y+z)*(y+z)+2*y*y);
        return y;
    }

    static Chains chains(double r) {
        Chains data = new Chains();
        data.left[0] = r;
        data.left[1] = root(-1, 4*r*r*r);
        data.right[0] = 1;
        data.right[1] = root(-r, 4);
        for (int k = 2; k < n; ++k) {
            for (double[] v : new double[][]{data.left, data.right})
                v[k] = v[k-1] * root(v[k-2]/v[k-1], 4);
        }
        return data;
    }

    static double search(double a, double b, Chains low, Chains high) {
        double scale = high.left[1] / low.left[1];
        double mid = (a+b)/2, best = 0;
        for (int i = 1; i < n-1; ++i) {
            int j = n-2-i;
            if (high.left[i]/scale > high.right[j]+1e-10 ||
                low.left[i]*scale < low.right[j]-1e-10) continue;
            Chains data = chains(mid);
            if (b-a > 1e-10)
                return Math.max(search(a,mid,low,data), search(mid,b,data,high));
            double[] x = new double[n];
            for (int k = 0; k <= i; ++k) x[i-k] = -data.left[k]/data.left[i];
            for (int k = 0; k <= j; ++k) x[i+1+k] = data.right[k]/data.right[j];
            double area = 2;
            for (int k = 1; k < n; ++k) {
                double u = x[k-1], v = x[k];
                area -= (v-u)*(u*u*u*u+v*v*v*v)/2;
            }
            best = Math.max(best, area);
        }
        return best;
    }

    static double solve() {
        return search(0, 1, chains(0), chains(1));
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.9f%n", solve());
    }
}
