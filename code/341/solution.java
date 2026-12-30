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
            long length = g.get(v);
            long end = position + v * length * (2*i + length - 1) / 2;
            while (n < limit && n * n * n <= end) {
                long offset = n * n * n - position - 1;
                // Assuming all groups have size i*v overshoots by at most one group.
                long skip = offset / (i * v);
                long used = v * skip * (2*i + skip - 1) / 2;
                if (used > offset) {
                    --skip;
                    used -= v * (i + skip);
                }
                answer += last + skip * v + 1 + (offset - used) / (i + skip);
                ++n;
            }
            position = end;
            last += v * length;
            i += length;
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
