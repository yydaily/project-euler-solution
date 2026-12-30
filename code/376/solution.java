import java.util.HashMap;
import java.util.Map;

class Solver {
    // Faces already assigned, then wins still needed for A>B, B>C, C>A.
    record State(int a, int b, int c, int u, int v, int w) {}

    static long solve(int n) {
        Map<State, Long> dp = new HashMap<>();
        dp.put(new State(0, 0, 0, 19, 19, 19), 1L);
        State goal = new State(6, 6, 6, 0, 0, 0);
        long total = 0, choose = 1;
        for (int used = 1; used <= Math.min(n, 18); ++used) {
            Map<State, Long> next = new HashMap<>();
            for (var entry : dp.entrySet()) {
                State p = entry.getKey();
                for (int i = p.a; i <= 6; ++i) {
                    int r = Math.max(0, p.u - (i-p.a)*p.b);
                    if (r > 6*(6-i)) break;
                    for (int j = p.b; j <= 6; ++j) {
                        int s = Math.max(0, p.v - (j-p.b)*p.c);
                        if (s > 6*(6-j)) break;
                        for (int k = p.c; k <= 6; ++k) {
                            if (i == p.a && j == p.b && k == p.c) continue;
                            int t = Math.max(0, p.w - (k-p.c)*p.a);
                            if (t > 6*(6-k)) break;
                            // Rotate to the least (face count, deficit), breaking ties cyclically.
                            int x = 20*i + r, y = 20*j + s, z = 20*k + t;
                            State key;
                            if (x <= y && x < z) key = new State(i,j,k,r,s,t);
                            else if (y <= z && y < x) key = new State(j,k,i,s,t,r);
                            else key = new State(k,i,j,t,r,s);
                            next.merge(key, entry.getValue(), Long::sum);
                        }
                    }
                }
            }
            dp = next;
            choose = choose * (n-used+1) / used;
            total += choose * dp.getOrDefault(goal, 0L);
        }
        return total / 3;  // Three rotations of each directed cycle.
    }

    public static void main(String[] args) {
        System.out.println(solve(30));
    }
}
