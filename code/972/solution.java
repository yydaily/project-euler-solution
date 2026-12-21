import java.util.ArrayList;
import java.util.HashMap;
class Solver {
    static class Point {
        long x, y, z;
        Point(long x, long y, long z) { this.x = x; this.y = y; this.z = z; }
    }

    static long gcd(long u, long v) {
        while (v != 0) {
            long rem = u % v;
            u = v;
            v = rem;
        }
        return u < 0 ? -u : u;
    }

    static long solve(int n) {
        ArrayList<Point> fractions = new ArrayList<>(), points = new ArrayList<>();
        for (int b = 1; b <= n; ++b)
            for (int a = 1-b; a < b; ++a)
                if (gcd(a,b) == 1) fractions.add(new Point(a,b,0));
        for (Point f : fractions) {
            for (Point g : fractions) {
                long x = f.x*g.y, y = f.y*g.x, z = f.y*g.y;
                if (x*x+y*y < z*z) points.add(new Point(x*z,y*z,x*x+y*y+z*z));
            }
        }
        long total = 0;
        for (Point p : points) {
            if (p.x < 0 || p.x > p.y) continue;
            int orbit = p.y == 0 ? 1 : (p.x == 0 || p.x == p.y ? 4 : 8);
            HashMap<Long,Integer> counts = new HashMap<>();
            for (Point q : points) {
                long u = q.x*p.z-p.x*q.z, v = q.y*p.z-p.y*q.z;
                if (u == 0 && v == 0) continue;
                long scale = gcd(u,v);
                if (u < 0 || (u == 0 && v < 0)) scale = -scale;
                long key = ((u/scale) << 32) + v/scale;
                total += 2*orbit*(counts.merge(key,1,Integer::sum)-1);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(12));
    }
}
