import java.util.*;

class Solver {
    static record Point(int x, int y, int z) {}

    static Point[] stations(int r) {
        int[] bad = new int[2 * r + 1];
        Arrays.fill(bad, 1);
        for (int p = 3; p <= 2 * r; p += 4) {
            if (bad[p] != 1) continue;
            for (int k = p; k <= 2 * r; k += p) {
                int t = bad[k / p];
                bad[k] = t % p == 0 ? t / p : t * p;
            }
        }
        List<List<Point>> pairs = new ArrayList<>();
        for (int i = 0; i <= 2 * r; ++i) pairs.add(new ArrayList<>());
        for (int a = 0; a * a <= 2 * r; ++a) {
            for (int b = 0; b <= a && a * a + b * b <= 2 * r; ++b) {
                pairs.get(a * a + b * b).add(new Point(a, b, 0));
            }
        }

        List<Point> points = new ArrayList<>();
        points.add(new Point(0, 0, -r));
        for (int z = 1 - r; z < r; ++z) {
            int u = r - z, v = r + z, g = bad[u];
            if (g != bad[v]) continue;
            // Multiply Gaussian factors, allowing either conjugate.
            Set<Integer> seen = new HashSet<>();
            for (Point a : pairs.get(u / g)) {
                for (Point b : pairs.get(v / g)) {
                    for (int sign = -1; sign <= 1; sign += 2) {
                        int x = Math.abs(a.x * b.x - sign * a.y * b.y) * g;
                        int y = Math.abs(a.y * b.x + sign * a.x * b.y) * g;
                        if (seen.add(Math.max(x, y))) {
                            points.add(new Point(Math.max(x, y), Math.min(x, y), z));
                        }
                    }
                }
            }
        }
        points.add(new Point(0, 0, r));
        return points.toArray(new Point[0]);
    }

    static double relax(Point p, Point q, double cost, double best, int r) {
        double dz = p.z - q.z;
        if (cost + dz * dz >= best) return best;
        double dx = p.x - q.x, dy = p.y - q.y;
        double chord2 = dx * dx + dy * dy + dz * dz;
        if (cost + chord2 >= best) return best;
        double arc = 2 * r * Math.asin(Math.sqrt(chord2) / (2 * r));
        return Math.min(best, cost + arc * arc);
    }

    static double risk(int r) {
        Point[] a = stations(r);
        int start = 0;
        while (a[start].z < 0) ++start;
        a = Arrays.copyOfRange(a, start, a.length);
        int size = a.length, next = size - 1;
        double[] dist = new double[size];
        Arrays.fill(dist, 1e30);
        dist[next] = 0;
        // Seed upper bounds with feasible paths in descending height order.
        // The window only affects speed. Dijkstra still checks all remaining pairs.
        for (int i = next - 1; i >= 0; --i) {
            for (int j = i + 1; j < size && j <= i + 128; ++j) {
                dist[i] = relax(a[j], a[i], dist[j], dist[i], r);
            }
        }
        while (size > 1) {
            Point p = a[next];
            double cost = dist[next];
            // Keep the settled points and their final distances at the back.
            --size;
            a[next] = a[size];
            dist[next] = dist[size];
            a[size] = p;
            dist[size] = cost;
            next = 0;
            for (int j = 0; j < size; ++j) {
                dist[j] = relax(p, a[j], cost, dist[j], r);
                if (dist[j] < dist[next]) next = j;
            }
        }

        // Join a northern path to the reflection of another such path.
        double answer = 1e30;
        for (int i = 0; i < a.length; ++i) {
            Point p = new Point(a[i].x, a[i].y, -a[i].z);
            if (dist[i] + 1.0 * p.z * p.z >= answer) continue;
            for (int j = 0; j <= i; ++j)
                answer = relax(p, a[j], dist[i] + dist[j], answer, r);
        }
        double halfCircle = Math.PI * r;
        return answer / (halfCircle * halfCircle);
    }

    static double solve() {
        double total = 0;
        for (int n = 1; n <= 15; ++n) total += risk((1 << n) - 1);
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve());
    }
}
