import java.util.ArrayList;
import static java.lang.Math.abs;
class Solver {
    static final long MOD = 1000000007;
    static class Edge {
        int i, j;
        long t;
        Edge(int i, int j, long t) { this.i = i; this.j = j; this.t = t; }
    }

    static long power(long w, long e) {
        e = (e % (MOD-1) + MOD-1) % (MOD-1);
        long v = 1;
        while (e > 0) {
            if (e % 2 == 1) v = v*w % MOD;
            w = w*w % MOD;
            e /= 2;
        }
        return v;
    }

    static boolean add(ArrayList<Edge> bounds, int i, int j, long t) {
        if (i == -j) return t >= 0;
        if (i == j) {
            j = 0;
            t = (t < 0 ? t-1 : t)/2;
        }
        if (abs(i) < abs(j)) {
            int tmp = i;
            i = j;
            j = tmp;
        }
        for (Edge e : bounds) {
            if (e.i == -i && e.j == -j && e.t < -t) return false;
            if (e.i == i && e.j == j) {
                if (t < e.t) e.t = t;
                return true;
            }
        }
        bounds.add(new Edge(i,j,t));
        return true;
    }

    static long eliminate(int n, long[] weights, ArrayList<Edge> bounds) {
        if (n == 0) return 1;
        long w = weights[n], total = 0;
        ArrayList<Edge> edges = new ArrayList<>(), rest = new ArrayList<>();
        for (Edge e : bounds) {
            if (abs(e.i) == n) edges.add(e);
            else rest.add(e);
        }
        for (int k = 0; k < edges.size(); ++k) {
            Edge e = edges.get(k);
            int a = e.i/n;
            ArrayList<Edge> child = new ArrayList<>();
            for (Edge z : rest) child.add(new Edge(z.i,z.j,z.t));
            boolean valid = true;
            // Set x_n to this endpoint and break ties by order of appearance.
            for (int l = 0; l < edges.size(); ++l) {
                if (k == l) continue;
                Edge f = edges.get(l);
                int sign = a*(f.i/n);
                long t = f.t - sign*e.t - (sign == 1 && l < k ? 1 : 0);
                if (!add(child, f.j, -sign*e.j, t)) {
                    valid = false;
                    break;
                }
            }
            if (!valid) continue;
            long[] reduced = weights.clone();
            int j = abs(e.j);
            if (j != 0) reduced[j] = weights[j] * (a*e.j < 0 ? w : power(w,-1)) % MOD;
            long scale = power(w, a*e.t + (a > 0 ? 1 : 0));
            long term = scale * eliminate(n-1, reduced, child) % MOD;
            total = (total + MOD + a*term) % MOD;
        }
        return total * power(w-1,-1) % MOD;
    }

    static long solve() {
        long[] seq = new long[1000];
        seq[0] = 1;
        seq[1] = 7;
        for (int i = 2; i < 1000; ++i)
            seq[i] = (7*seq[i-1] + seq[i-2]*seq[i-2]) % MOD;
        long total = 0;
        for (int k = 0; k < 1000; k += 10) {
            ArrayList<Edge> bounds = new ArrayList<>();
            int index = k;
            for (int i = 1; i <= 5; ++i) {
                add(bounds,-i,0,0);
                for (int j = i+1; j <= 5; ++j)
                    add(bounds,j,i,seq[index++]);
            }
            long[] weights = {1,2,3,5,7,11};
            total = (total + eliminate(5, weights, bounds)) % MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
