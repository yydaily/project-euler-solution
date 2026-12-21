import java.util.ArrayList;
import java.util.List;

class Solver {
    static final int mod = 83456729;
    static final int[] key = {1,3,5,7,11,13,15,17,21,33};

    static int gcd(int a, int b) {
        return b == 0 ? a : gcd(b, a % b);
    }

    static class Groups {
        int[] count, stride, rank;
        List<List<Integer>> layer = new ArrayList<>();

        Groups(int... sizes) {
            count = sizes;
            stride = new int[count.length];
            int states = 1;
            for (int i = 0; i < count.length; ++i) {
                stride[i] = states;
                states *= count[i]+1;
            }
            rank = new int[states];
            for (int i = 0; i <= 17; ++i) layer.add(new ArrayList<>());
            for (int code = 0; code < states; ++code) {
                int used = 0;
                for (int g = 0; g < count.length; ++g)
                    used += code / stride[g] % (count[g]+1);
                rank[code] = layer.get(used).size();
                layer.get(used).add(code);
            }
        }
    }

    static int solve() {
        Groups even = new Groups(5,4,2,2,1,1,1,1);
        Groups odd = new Groups(4,3,2,1,1,1,1,1,1,1);
        boolean[][] ok = new boolean[10][10];
        for (int g = 0; g < 10; ++g)
            for (int h = 0; h < 10; ++h) ok[g][h] = gcd(key[g],key[h]) == 1;
        int[] dp = {1};
        int rows = 1, cols = 1, width = 1;
        for (int step = 0; step < 33; ++step) {
            Groups s = step % 2 == 0 ? even : odd;
            List<Integer> codes = s.layer.get(step/2+1);
            int groups = s.count.length;
            int[] next = new int[codes.size()*rows*groups];
            for (int i = 0; i < codes.size(); ++i) {
                int code = codes.get(i);
                for (int g = 0; g < groups; ++g) {
                    int used = code / s.stride[g] % (s.count[g]+1);
                    if (used == 0) continue;
                    int prev = s.rank[code-s.stride[g]];
                    for (int j = 0; j < rows; ++j) {
                        long ways = 0;
                        for (int h = 0; h < width; ++h)
                            if (ok[g][h]) ways += dp[(j*cols+prev)*width+h];
                        next[(i*rows+j)*groups+g] = (int)(ways * (s.count[g]-used+1) % mod);
                    }
                }
            }
            cols = rows;
            rows = codes.size();
            width = groups;
            dp = next;
        }
        int sum = 0;
        for (int x : dp) sum = (sum+x) % mod;
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
