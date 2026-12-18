import java.util.*;

class Solver {
    static long solve(int limit) {
        ArrayList<Integer> g = new ArrayList<>(Arrays.asList(0, 1, 2));
        long position = 0, last = 0, i = 1, n = 1, answer = 0;
        // G(i) = v for a run of G(v) successive indices i.
        for (int v = 1; n < limit; ++v) {
            if (v == g.size()) {
                g.add(1 + g.get(v - g.get(g.get(v - 1))));
            }
            for (int r = 0; r < g.get(v); ++r, ++i) {
                long end = position + i * v;
                while (n < limit && n * n * n <= end) {
                    answer += last + (n * n * n - position + i - 1) / i;
                    ++n;
                }
                position = end;
                last += v;
            }
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
