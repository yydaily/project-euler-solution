import java.util.ArrayList;
import java.util.List;

class Solver {
    record Pair(long x, long y) {}

    static List<Pair> products(List<Pair> factors, int start) {
        // Keep each first factor fixed. Later factors can use either conjugate.
        List<Pair> values = new ArrayList<>();
        for (int j = start; j < factors.size(); j += 2) {
            long x = factors.get(j).x, y = factors.get(j).y;
            int size = values.size();
            for (int i = 0; i < size; ++i) {
                long a = values.get(i).x, b = values.get(i).y;
                values.add(new Pair(a*x - b*y, a*y + b*x));
                values.add(new Pair(a*x + b*y, b*x - a*y));
            }
            values.add(new Pair(x, y));
        }
        for (int i = 0; i < values.size(); ++i) {
            long x = Math.abs(values.get(i).x), y = Math.abs(values.get(i).y);
            values.set(i, new Pair(Math.max(x, y), Math.min(x, y)));
        }
        return values;
    }

    static int lowerBound(List<Pair> right, long x, long y) {
        int low = 0, high = right.size();
        while (low < high) {
            int mid = (low + high) / 2;
            Pair v = right.get(mid);
            if (v.y * x < v.x * y) low = mid + 1;
            else high = mid;
        }
        return low;
    }

    public static void main(String[] args) {
        List<Pair> factors = new ArrayList<>();
        for (int p = 5; p < 150; p += 4) {
            boolean prime = true;
            for (int d = 2; d * d <= p; ++d)
                if (p % d == 0) prime = false;
            if (!prime) continue;
            for (int x = 1; x * x < p; ++x) {
                int y = (int) Math.sqrt(p - x * x);
                if (x * x + y * y == p) {
                    factors.add(new Pair(x, y));
                    break;
                }
            }
        }

        List<Pair> right = products(factors, 1);
        right.sort((u, v) -> Long.compare(u.y * v.x, v.y * u.x));
        int n = right.size();
        long[] sx = new long[n + 1], sy = new long[n + 1];
        for (int i = 0; i < n; ++i) {
            sx[i + 1] = sx[i] + right.get(i).x;
            sy[i + 1] = sy[i] + right.get(i).y;
        }

        long total = sy[n];
        for (Pair v : products(factors, 0)) {
            long a = v.x, b = v.y;
            total += b;
            // Sum |ay-bx| and min(ay+bx, ax-by) across all right products.
            int i = lowerBound(right, a, b);
            int j = lowerBound(right, a + b, a - b);
            total += 2*a*sy[n];
            total += 2*(b*sx[i] - a*sy[i]);
            total += (a - b)*(sx[n] - sx[j]) - (a + b)*(sy[n] - sy[j]);
        }
        System.out.println(total);
    }
}
