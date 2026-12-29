import java.util.ArrayList;
import java.util.List;

class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    public static void main(String[] args) {
        final int limit = 120_000;
        // An edge u < v requires u^2 + uv + v^2 to be a square.
        List<List<Integer>> edges = new ArrayList<>(limit);
        for (int i = 0; i < limit; i++)
            edges.add(new ArrayList<>());
        for (int m = 2; m * m < 3 * limit; m++) {
            for (int n = 1; n < m && m * (m + 2 * n) < 3 * limit; n++) {
                int u = m * m - n * n, v = n * (2 * m + n);
                if (u >= v || gcd(m, n) != 1)
                    continue;
                int factor = gcd(u, v); // Either 1 or 3.
                u /= factor;
                v /= factor;
                for (int k = 1; k * (u + v) < limit; k++)
                    edges.get(k * u).add(k * v);
            }
        }

        boolean[] sums = new boolean[limit + 1];
        int[] marked = new int[limit];
        for (int p = 1; 3 * p < limit; p++) {
            if (edges.get(p).size() < 2)
                continue;
            // Use p as a stamp so no clearing is needed between vertices.
            for (int r : edges.get(p))
                marked[r] = p;
            for (int q : edges.get(p)) {
                if (p + 2 * q >= limit)
                    continue;
                for (int r : edges.get(q))
                    if (marked[r] == p && p + q + r <= limit)
                        sums[p + q + r] = true;
            }
        }

        int total = 0;
        for (int s = 1; s <= limit; s++)
            if (sums[s])
                total += s;
        System.out.println(total);
    }
}
