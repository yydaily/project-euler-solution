import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

class Solver {
    static boolean isSquare(int n) {
        int root = (int) Math.sqrt(n);
        return root * root == n;
    }

    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static List<List<Integer>> legSquares(int low) {
        // Group both squared legs by hypotenuse in [low, 2*low).
        List<List<Integer>> groups = new ArrayList<>();
        for (int i = 0; i < low; i++)
            groups.add(new ArrayList<>());
        int high = 2 * low;
        for (int m = 2; m * m < high; m++) {
            for (int n = 1 + m % 2; n < m; n += 2) {
                int base = m * m + n * n;
                if (base >= high)
                    break;
                if (gcd(m, n) != 1)
                    continue;
                int first = (low + base - 1) / base * base;
                for (int h = first; h < high; h += base) {
                    int k = h / base;
                    int u = k * (m * m - n * n), v = 2 * k * m * n;
                    groups.get(h - low).add(u * u);
                    groups.get(h - low).add(v * v);
                }
            }
        }
        return groups;
    }

    public static void main(String[] args) {
        int best = 0;
        for (int low = 1; best == 0 || low * low < best; low *= 2) {
            List<List<Integer>> groups = legSquares(low);
            for (int h = low; h < 2 * low && (best == 0 || h * h < best); h++) {
                int a = h * h;
                List<Integer> legs = groups.get(h - low);
                Collections.sort(legs);
                for (int i = 0; i < legs.size(); i++) {
                    int c = legs.get(i);
                    for (int j = 0; j < i; j++) {
                        int d = legs.get(j);
                        int b = c + d - a; // x-y
                        if (b > 0 && (c - d) % 2 == 0 && isSquare(b)) {
                            int total = a + (c - d) / 2;
                            if (best == 0 || total < best)
                                best = total;
                        }
                    }
                }
            }
        }
        System.out.println(best);
    }
}
