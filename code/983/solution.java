import java.util.ArrayList;
import java.util.HashSet;
class Solver {
    static ArrayList<Integer> dirs = new ArrayList<>();
    static HashSet<Integer> bad = new HashSet<>();
    static int[] chosen = new int[10];

    static boolean compatible(int size) {
        int last = 1 << (size-1);
        for (int mask = 1; mask < last; ++mask) {
            int count = Integer.bitCount(mask);
            if (count < 3 || count%2 == 0) continue;
            int blocked = 0;
            for (int signs = mask; ; signs = (signs-1)&mask) {
                int sum = chosen[size-1];
                for (int i = 0; i < size-1; ++i) {
                    int bit = 1 << i;
                    if ((mask & bit) != 0) sum += (signs & bit) == 0 ? chosen[i] : -chosen[i];
                }
                if (sum == 0) return false;
                if (bad.contains(sum)) {
                    if (count+1 < 10) return false;
                    blocked |= 1 << (Integer.bitCount(signs)%2);
                    if (blocked == 3) return false;
                }
                if (signs == 0) break;
            }
        }
        return true;
    }

    static boolean visit(int start, int size) {
        if (size == 10) return true;
        for (int i = start; i+10-size <= dirs.size(); ++i) {
            chosen[size] = dirs.get(i);
            if (compatible(size+1) && visit(i+1,size+1)) return true;
        }
        return false;
    }

    static int solve() {
        for (int m = 1; m <= 10000; ++m) {
            dirs.clear();
            for (int x = 0; x*x <= m; ++x) {
                int y = (int)Math.sqrt(m-x*x);
                if (x*x+y*y != m) continue;
                dirs.add(4096*x+y);
                if (x*y != 0) dirs.add(4096*x-y);
            }
            if (dirs.size() < 10) continue;
            bad.clear();
            for (int a : dirs) {
                for (int b : dirs) {
                    bad.add(a+b);
                    bad.add(a-b);
                    bad.add(-a+b);
                    bad.add(-a-b);
                }
            }
            if (visit(0,0)) return m;
        }
        return -1;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
