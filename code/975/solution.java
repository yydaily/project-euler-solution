import static java.lang.Math.*;
class Solver {
    static double[] extrema(int a, int b) {
        int s = a+b, d = b-a, den = s*d;
        double[] values = new double[b+2];
        int k = 1, i = 2*d, j = s;
        while (i < den || j < den) {
            if (i == j) {
                i += 2*d;
                j += 2*s;
                continue;
            }
            long t = min(i,j);
            if (i < j) i += 2*d;
            else j += 2*s;
            double x = cos(PI*((t*a)%(2*den))/den);
            double y = cos(PI*((t*b)%(2*den))/den);
            values[k++] = 0.5 - (b*x+a*y)/(2*s);
        }
        values[k] = 1;
        return values;
    }

    static double path(int a, int b, int c, int d) {
        double[] x = extrema(a,b), y = extrema(c,d);
        int i = 1, j = 1, dx = 1, dy = 1;
        boolean up = true;
        double z = 0, total = 0, error = 0;
        while (true) {
            double u = x[i], v = y[j];
            if (u == v) return total + (1-z);
            double h;
            if ((u < v) == up) {
                h = u;
                dy = -dy;
            } else {
                h = v;
                dx = -dx;
            }
            i += dx;
            j += dy;
            double change = abs(h-z)-error;
            double temp = total+change;
            error = (temp-total)-change;
            total = temp;
            up = !up;
            z = h;
        }
    }

    static boolean prime(int p) {
        for (int i = 2; i*i <= p; ++i)
            if (p%i == 0) return false;
        return true;
    }

    static double solve(int low, int high) {
        double sum = 0;
        for (int q = low; q <= high; ++q)
            if (prime(q))
                for (int p = low; p < q; ++p)
                    if (prime(p)) sum += path(p,q,p,2*q-p);
        return sum;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.5f%n", solve(500, 1000));
    }
}
