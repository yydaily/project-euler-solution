import java.util.*;

class Solver {
    static record Point(int x, int y) {}

    static long solve(long steps) {
        final int PERIOD = 104;
        final int[] dx = {0, 1, 0, -1}, dy = {1, 0, -1, 0};
        Set<Point> black = new HashSet<>();
        int x = 0, y = 0, dir = 0;
        long skipped = 0;
        while (steps > 0) {
            Set<Point> old = new HashSet<>(black);
            int sx = x, sy = y, facing = dir;
            List<Point> path = new ArrayList<>();
            int length = (int) Math.min(steps, 1L * PERIOD);
            for (int t = 0; t < length; ++t) {
                Point here = new Point(x, y);
                path.add(here);
                if (black.remove(here)) {
                    dir = (dir + 3) % 4;
                } else {
                    black.add(here);
                    dir = (dir + 1) % 4;
                }
                x += dx[dir];
                y += dy[dir];
            }
            steps -= length;
            int a = x - sx, b = y - sy;
            if (steps < PERIOD || facing != dir || (a == 0 && b == 0)) continue;

            // Compare the entire forward half-plane in the ant's moving frame.
            int edge = 0;
            for (Point z : path) edge = Math.min(edge, (z.x - sx) * a + (z.y - sy) * b);
            Set<Point> before = new HashSet<>(), after = new HashSet<>();
            for (Point z : old) {
                if ((z.x - sx) * a + (z.y - sy) * b >= edge) before.add(z);
            }
            for (Point z : black) {
                if ((z.x - x) * a + (z.y - y) * b >= edge) after.add(new Point(z.x - a, z.y - b));
            }
            if (before.equals(after)) {
                skipped = steps / PERIOD * ((long) black.size() - old.size());
                steps %= PERIOD;
            }
        }
        return skipped + black.size();
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
