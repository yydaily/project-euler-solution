import java.util.Arrays;
class Solver {
    static class Hull {
        long[] x = new long[16], y = new long[16];
        int k = -1;

        void add(long i, long v) {
            while (k > 0 && (y[k] - y[k-1]) * (i - x[k]) >=
                            (v - y[k]) * (x[k] - x[k-1])) {
                --k;
            }
            if (++k == x.length) {
                x = Arrays.copyOf(x, 2*k);
                y = Arrays.copyOf(y, 2*k);
            }
            x[k] = i;
            y[k] = v;
        }

        long dx(int i) { return x[i+1] - x[i]; }
        long dy(int i) { return y[i+1] - y[i]; }
        int last() { return k; }
    }

    static long solve(int n) {
        Hull a = new Hull(), b = new Hull();
        long s = 102022661, total = 0;
        for (int k = 0; k < n; ++k) {
            long t = s * s % 998388889;
            a.add(k, s);
            b.add(k, t);
            total += s + t;
            s = t * t % 998388889;
        }

        // Take the edge with smaller slope, charging the other coordinate.
        int i = 0, j = 0;
        while (i < a.last() || j < b.last()) {
            if (j == b.last() || (i < a.last() && a.dy(i) * b.dx(j) <= b.dy(j) * a.dx(i))) {
                total += a.dx(i) * b.y[j];
                ++i;
            } else {
                total += b.dx(j) * a.y[i];
                ++j;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
