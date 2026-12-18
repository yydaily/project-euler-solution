import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.Locale;

class Solver {
    record Point(int x, int y) {}
    record Edge(int x, int y, int score) {}

    static long state = 290797;

    static int coordinate() {
        state = state * state % 50515093;
        return (int) (state % 2000) - 1000;
    }

    static int cross(Point a, Point b) {
        return a.x * b.y - a.y * b.x;
    }

    static int compare(Point a, Point b) {
        return a.y == b.y ? a.x - b.x : a.y - b.y;
    }

    public static void main(String[] args) {
        Point[] points = new Point[500];
        for (int i = 0; i < points.length; ++i) points[i] = new Point(coordinate(), coordinate());
        Arrays.sort(points, Solver::compare);
        int best = 0;
        for (int start = 0; start < points.length; ++start) {
            Point o = points[start];
            Point[] rays = new Point[points.length - start - 1];
            List<List<Edge>> incoming = new ArrayList<>();
            for (int i = 0; i < rays.length; ++i) {
                Point p = points[start + 1 + i];
                rays[i] = new Point(p.x - o.x, p.y - o.y);
                incoming.add(new ArrayList<>());
            }
            Arrays.sort(rays, (a, b) -> cross(a, b) == 0 ? compare(b, a) : cross(b, a));
            for (int i = 0; i < rays.length; ++i) {
                Point p = rays[i];
                boolean nearest = i + 1 == rays.length || cross(p, rays[i + 1]) != 0;
                int bx = 0, by = 0;
                for (int j = i + 1; j < rays.length; ++j) {
                    int area = cross(p, rays[j]);
                    int dx = rays[j].x - p.x, dy = rays[j].y - p.y;
                    // A previous direction strictly to the left blocks this triangle.
                    if (area == 0 || bx * dy < by * dx) continue;
                    bx = dx;
                    by = dy;
                    int prefix = 0;
                    if (nearest) {
                        for (Edge e : incoming.get(i)) {
                            if (e.x * dy > e.y * dx) prefix = Math.max(prefix, e.score);
                        }
                    }
                    incoming.get(j).add(new Edge(dx, dy, prefix + area));
                    best = Math.max(best, prefix + area);
                }
            }
        }
        System.out.printf(Locale.ROOT, "%.1f%n", best / 2.0);
    }
}
