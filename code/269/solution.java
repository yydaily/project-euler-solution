import java.util.HashMap;

class Solver {
    record State(int a, int b, int c) {}

    static long count(int a, int b, int c) {
        var zero = new State(0, 0, 0);
        var dp = new HashMap<State, Long>();
        dp.put(zero, 1L);
        for (int pos = 0; pos < 16; ++pos) {
            var next = new HashMap<State, Long>();
            for (var entry : dp.entrySet()) {
                State s = entry.getKey();
                for (int d = pos == 0 ? 1 : 0; d <= 9; ++d) {
                    int x = s.a + d, y = s.b + d, z = s.c + d;
                    if (x % a != 0 || (b != 0 && y % b != 0) || (c != 0 && z % c != 0)) continue;
                    State out = new State(-x / a, b == 0 ? 0 : -y / b, c == 0 ? 0 : -z / c);
                    next.merge(out, entry.getValue(), Long::sum);
                }
            }
            dp = next;
        }
        return dp.getOrDefault(zero, 0L);
    }

    public static void main(String[] args) {
        // Nonzero last digit is divisible by the product of the distinct roots.
        long total = 1000000000000000L;
        for (int a = 1; a <= 9; ++a) {
            total += count(a, 0, 0);
            for (int b = a + 1; a * b <= 9; ++b) {
                total -= count(a, b, 0);
                for (int c = b + 1; a * b * c <= 9; ++c)
                    total += count(a, b, c);
            }
        }
        System.out.println(total);
    }
}
