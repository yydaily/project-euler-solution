import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

class Solver {
    static final int N = 200000, BLOCK = 625;  // Four base-5 digits.

    static int[] digitSums(int base) {
        int[] sums = new int[N + 1];
        for (int i = 1; i <= N; ++i) sums[i] = sums[i / base] + i % base;
        return sums;
    }

    public static void main(String[] args) {
        int[] binary = digitSums(2), five = digitSums(5);
        int need2 = binary[N] + 12, need5 = five[N] + 48;
        long total = 0;
        for (int carry = 0; carry <= 2; ++carry) {
            int low = N % BLOCK + carry * BLOCK, high = N / BLOCK - carry;
            Map<Integer, List<int[]>> groups = new HashMap<>();
            for (int a = 0; a < BLOCK; ++a) {
                for (int b = 0; b < BLOCK; ++b) {
                    int c = low - a - b;
                    if (c < 0 || c >= BLOCK) continue;
                    int weight = five[a] + five[b] + five[c];
                    groups.computeIfAbsent(weight, k -> new ArrayList<>()).add(new int[]{a, b, c});
                }
            }

            // Only the high parts are sorted. Low triples are ordered.
            for (int x = 0; 3 * x <= high; ++x) {
                for (int y = x; 2 * y <= high - x; ++y) {
                    int z = high - x - y;
                    int threshold = need5 - five[x] - five[y] - five[z];
                    int count = 0;
                    for (var entry : groups.entrySet()) {
                        if (entry.getKey() < threshold) continue;
                        for (int[] t : entry.getValue()) {
                            if (binary[x * BLOCK + t[0]] + binary[y * BLOCK + t[1]]
                                    + binary[z * BLOCK + t[2]] >= need2) ++count;
                        }
                    }
                    int ways = x == z ? 1 : (x == y || y == z ? 3 : 6);
                    total += count * ways;
                }
            }
        }
        System.out.println(total);
    }
}
