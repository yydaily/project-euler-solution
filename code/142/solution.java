import java.util.ArrayList;
import java.util.List;

class Solver {
    static boolean isSquare(int n) {
        int root = (int) Math.sqrt(n);
        return root * root == n;
    }

    public static void main(String[] args) {
        // Both x+z and x-z are squares with square complements in A = x+y.
        int best = 0;
        for (int h = 1; best == 0 || h * h < best; h++) {
            int a = h * h;
            List<Integer> legs = new ArrayList<>();
            for (int i = 1; i < h; i++) {
                int c = i * i;
                if (!isSquare(a - c))
                    continue;
                for (int d : legs) {
                    int b = c + d - a; // x-y
                    if (b > 0 && (c - d) % 2 == 0 && isSquare(b)) {
                        int total = a + (c - d) / 2;
                        if (best == 0 || total < best)
                            best = total;
                    }
                }
                legs.add(c);
            }
        }
        System.out.println(best);
    }
}
