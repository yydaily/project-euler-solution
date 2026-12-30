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
            for (int first = 0, end; first < rays.length; first = end) {
                end = first + 1;
                while (end < rays.length && cross(rays[first], rays[end]) == 0) ++end;
                // Process sources nearest first so incoming edges are in angular order.
                for (int i = end - 1; i >= first; --i) {
                    Point p = rays[i];
                    List<Edge> previous = incoming.get(i);
                    int cursor = i == end - 1 ? 0 : previous.size();
                    int bx = 0, by = 0, prefix = 0;
                    for (int j = end; j < rays.length; ++j) {
                        int dx = rays[j].x - p.x, dy = rays[j].y - p.y;
                        if (bx * dy < by * dx) continue;
                        bx = dx;
                        by = dy;
                        // Valid outgoing directions only turn left.
                        while (cursor < previous.size()) {
                            Edge e = previous.get(cursor);
                            if (e.x * dy <= e.y * dx) break;
                            prefix = Math.max(prefix, e.score);
                            ++cursor;
                        }
                        int score = prefix + cross(p, rays[j]);
                        incoming.get(j).add(new Edge(dx, dy, score));
                        best = Math.max(best, score);
                    }
                }
            }
        }
        System.out.printf(Locale.ROOT, "%.1f%n", best / 2.0);
    }
}
