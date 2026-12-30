import java.util.ArrayList;

class Solver {
    static class Point {
        int x, y, z;
        Point(int x, int y, int z) {
            this.x = x;
            this.y = y;
            this.z = z;
        }
    }

    static double smallest(int r) {
        int square = r * r;
        ArrayList<Point> points = new ArrayList<>();
        for (int x = -r; x <= r; ++x) {
            for (int y = -r; y <= r; ++y) {
                int rest = square - x*x - y*y;
                if (rest < 0) continue;
                int z = (int) Math.sqrt(rest);
                // One point per antipodal pair.
                if (z*z == rest && (z > 0 || y > 0 || (y == 0 && x > 0)))
                    points.add(new Point(x, y, z));
            }
        }

        // Fix a representative of the first vertex under signed permutations.
        long top = r, bottom = 1;
        for (Point a : points) {
            if (a.x < a.y || a.y < a.z || a.z < 0) continue;
            // Choose the first vertex with largest absolute coordinate.
            ArrayList<Point> choices = new ArrayList<>();
            for (Point p : points)
                if (Math.abs(p.x) <= a.x && Math.abs(p.y) <= a.x && Math.abs(p.z) <= a.x)
                    choices.add(p);
            for (int i = 0; i < choices.size(); ++i) {
                Point b = choices.get(i);
                int u = a.y*b.z - a.z*b.y;
                int v = a.z*b.x - a.x*b.z;
                int w = a.x*b.y - a.y*b.x;
                int ab = a.x*b.x + a.y*b.y + a.z*b.z;
                for (int j = i + 1; j < choices.size(); ++j) {
                    Point c = choices.get(j);
                    int det = Math.abs(u*c.x + v*c.y + w*c.z);
                    if (det == 0 || det * bottom >= 4 * square * top) continue;
                    int ac = a.x*c.x + a.y*c.y + a.z*c.z;
                    int bc = b.x*c.x + b.y*c.y + b.z*c.z;
                    // Maximize over both signs of each other vertex.
                    int den = square + Math.max(ab + Math.abs(ac + bc), -ab + Math.abs(ac - bc));
                    if (det * bottom < top * den) {
                        top = det;
                        bottom = den;
                    }
                }
            }
        }
        return 2 * square * Math.atan((double) top / (r * bottom));
    }

    static double solve() {
        double total = 0;
        for (int r = 1; r <= 50; ++r) total += smallest(r);
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.6f%n", solve());
    }
}
