import java.util.ArrayList;

class Solver {
    static final double INF = Double.POSITIVE_INFINITY;

    static double time(int dx, int y, int z) {
        if (y == z) return (double) dx/y;
        return Math.hypot(dx, z-y)*Math.log1p((double)(z-y)/y)/(z-y);
    }

    static double upperBound(int d) {
        // Use rounded points only to obtain a feasible path.
        int[] y = new int[d+1];
        double[] dist = new double[d+1];
        y[0] = 1;
        for (int x = 1; x <= d; x++) {
            y[x] = (int)Math.round(Math.sqrt(1+x*(d-x)));
            double best = INF;
            if (x == 1 || x == d) {
                int z = Math.max(y[x-1], y[x]);
                for (int t = 1; t <= z; t++)
                    best = Math.min(best, dist[x-1]+Math.log(t)+time(1, t, z));
            } else {
                for (int i = Math.max(0, x-64); i < x; i++)
                    best = Math.min(best, dist[i]+time(x-i, y[i], y[x]));
            }
            dist[x] = best;
        }
        return dist[d]+1e-9;
    }

    static class Step {
        int dx, dy;
        double factor;
        Step(int k, int h) {
            dx = k;
            dy = h;
            factor = Math.hypot(k, h)/h;
        }
    }

    static ArrayList<Step> steps(int cap, int d) {
        ArrayList<Step> result = new ArrayList<>();
        for (int k = 2; k <= d && k*k <= 8*cap; k++) {
            for (int h = 1; h < cap; h++) {
                // Find the lattice point just above this primitive segment.
                int a = 1;
                while (a < k && (a*h+1)%k != 0) a++;
                if (a == k) continue;
                int b = (a*h+1)/k;
                int q = k*k+h*h, m = k*a+h*b;
                if ((double)k*m*(q-m) <= (double)q*(cap+h)*(cap+h)/cap) {
                    result.add(new Step(k, h));
                    result.add(new Step(k, -h));
                }
            }
        }
        return result;
    }

    static double solve(int d) {
        if (d == 0) return 0;
        double half = d/2.0, c = Math.cosh(upperBound(d)/2);
        c *= c;
        double e = c-1-half*half;
        int[] low = new int[d+1], high = new int[d+1];
        int cap = 0;
        for (int x = 0; x <= d; x++) {
            double u = (x-half)*(x-half);
            double mid = c+e-u, r = 2*Math.sqrt(c*e*(1-u/(c-1)));
            low[x] = Math.max(1, (int)Math.sqrt(Math.max(0.0, mid-r)));
            high[x] = (int)Math.ceil(Math.sqrt(mid+r));
            cap = Math.max(cap, high[x]);
        }

        ArrayList<Step> moves = steps(cap, d);
        double[] logY = new double[cap+1];
        for (int y = 1; y <= cap; y++) logY[y] = Math.log(y);
        double[] unit = new double[cap+1];
        for (int h = 1; h <= cap; h++) unit[h] = Math.hypot(1, h)/h;
        int center = d/2, maxStep = moves.isEmpty() ? 1 : moves.get(moves.size()-1).dx;
        double[][] dist = new double[center+1][];
        double answer = INF;
        // Beyond center consider only the first edge entering the right half.
        for (int x = 0; x <= Math.min(d, center+maxStep); x++) {
            double[] cur = new double[high[x]-low[x]+1];
            for (int y = low[x]; y <= high[x]; y++) {
                double best = x == 0 ? logY[y] : INF;
                if (x > 0 && x <= center+1) {
                    for (int z = low[x-1]; z <= high[x-1]; z++) {
                        double cost = y == z ? 1.0/y : unit[Math.abs(y-z)]*Math.abs(logY[y]-logY[z]);
                        best = Math.min(best, dist[x-1][z-low[x-1]]+cost);
                    }
                }
                cur[y-low[x]] = best;
            }
            for (Step s : moves) {
                int p = x-s.dx;
                if (p < 0) break;
                if (p > center) continue;
                int lo = Math.max(low[x], low[p]+s.dy);
                int hi = Math.min(high[x], high[p]+s.dy);
                for (int y = lo; y <= hi; y++) {
                    int z = y-s.dy, i = y-low[x];
                    double t = dist[p][z-low[p]]+s.factor*(logY[y]-logY[z]);
                    if (t < cur[i]) cur[i] = t;
                }
            }
            if (x > center) {
                // The reversed suffix reflects to a path from the origin to d-x.
                for (int i = 0; i < cur.length; i++)
                    answer = Math.min(answer, cur[i]+dist[d-x][i]);
                continue;
            }
            // All vertical paths are covered by an upward and a downward sweep.
            for (int i = 1; i < cur.length; i++) {
                int y = low[x]+i;
                cur[i] = Math.min(cur[i], cur[i-1]+(logY[y]-logY[y-1]));
            }
            for (int i = cur.length-2; i >= 0; i--) {
                int y = low[x]+i;
                cur[i] = Math.min(cur[i], cur[i+1]+(logY[y+1]-logY[y]));
            }
            dist[x] = cur;
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.9f%n", solve(10000));
    }
}
