import java.util.HashSet;
import java.util.Set;

class Solver {
    record Segment(int x, int y, int a, int b) {}
    record Point(int x, int y, int denominator) {}

    static long seed = 290797;

    static int next() {
        seed = seed * seed % 50515093;
        return (int) (seed % 500);
    }

    static int gcd(int x, int y) {
        while (y != 0) {
            int r = x % y;
            x = y;
            y = r;
        }
        return Math.abs(x);
    }

    static boolean interior(int t, int det) {
        return (0 < t && t < det) || (det < t && t < 0);
    }

    public static void main(String[] args) {
        Segment[] lines = new Segment[5000];
        Set<Point> points = new HashSet<>();
        for (int i = 0; i < lines.length; ++i) {
            int x = next(), y = next(), a = next() - x, b = next() - y;
            lines[i] = new Segment(x, y, a, b);
            for (int j = 0; j < i; ++j) {
                Segment line = lines[j];
                int c = line.a, d = line.b, det = a * d - b * c;
                int dx = line.x - x, dy = line.y - y;
                int t = dx * d - dy * c, s = dx * b - dy * a;
                if (!interior(t, det) || !interior(s, det)) continue;

                // Normalize homogeneous coordinates to a positive denominator.
                int px = x * det + a * t, py = y * det + b * t;
                int g = gcd(gcd(px, py), det);
                if (det < 0) g = -g;
                points.add(new Point(px / g, py / g, det / g));
            }
        }
        System.out.println(points.size());
    }
}
