import java.util.HashMap;
import java.util.Map;

class Solver {
    static int grids(int s) {
        // Three columns suffice. The final two fields are the diagonals.
        int[] outer = new int[1000], inner = new int[1000];
        int rows = 0;
        for (int a = 0; a <= 9; ++a) {
            for (int b = 0; b <= 9; ++b) {
                for (int c = 0; c <= 9; ++c) {
                    int d = s - a - b - c;
                    if (d < 0 || d > 9) continue;
                    int columns = (a << 24) | (b << 18) | (c << 12);
                    outer[rows] = columns | (a << 6) | d;
                    inner[rows] = columns | (b << 6) | c;
                    ++rows;
                }
            }
        }

        Map<Integer, Integer> counts = new HashMap<>();
        for (int i = 0; i < rows; ++i) {
            for (int j = 0; j < rows; ++j) counts.merge(outer[i] + inner[j], 1, Integer::sum);
        }
        int target = 0, total = 0;
        for (int i = 0; i < 5; ++i) target = target * 64 + s;
        for (var entry : counts.entrySet()) {
            // Reflect the lower half vertically, swapping diagonal contributions.
            int key = entry.getKey();
            int flipped = (key & ~4095) | ((key & 63) << 6) | ((key >> 6) & 63);
            total += entry.getValue() * counts.getOrDefault(target - flipped, 0);
        }
        return total;
    }

    public static void main(String[] args) {
        int total = grids(18);
        for (int s = 0; s < 18; ++s) total += 2 * grids(s);
        System.out.println(total);
    }
}
