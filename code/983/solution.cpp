#include <iostream>
#include <vector>
#include <cmath>
#include <unordered_set>
using namespace std;
vector<int> dirs;
unordered_set<int> bad;
int chosen[10];

bool compatible(int size) {
    int last = 1 << (size-1);
    for (int mask = 1; mask < last; ++mask) {
        int count = __builtin_popcount(mask);
        if (count < 3 || count%2 == 0) continue;
        int blocked = 0;
        for (int signs = mask; ; signs = (signs-1)&mask) {
            int sum = chosen[size-1];
            for (int i = 0; i < size-1; ++i) {
                int bit = 1 << i;
                if ((mask & bit) != 0) sum += (signs & bit) == 0 ? chosen[i] : -chosen[i];
            }
            if (sum == 0) return false;
            if (bad.count(sum) != 0) {
                if (count+1 < 10) return false;
                blocked |= 1 << (__builtin_popcount(signs)%2);
                if (blocked == 3) return false;
            }
            if (signs == 0) break;
        }
    }
    return true;
}

bool visit(int start, int size) {
    if (size == 10) return true;
    for (int i = start; i+10-size <= (int)dirs.size(); ++i) {
        chosen[size] = dirs[i];
        if (compatible(size+1) && visit(i+1,size+1)) return true;
    }
    return false;
}

int solve() {
    for (int m = 1; m <= 10000; ++m) {
        dirs.clear();
        for (int x = 0; x*x <= m; ++x) {
            int y = (int)sqrt(m-x*x);
            if (x*x+y*y != m) continue;
            dirs.push_back(4096*x+y);
            if (x*y != 0) dirs.push_back(4096*x-y);
        }
        if (dirs.size() < 10) continue;
        bad.clear();
        for (int a : dirs) {
            for (int b : dirs) {
                bad.insert(a+b);
                bad.insert(a-b);
                bad.insert(-a+b);
                bad.insert(-a-b);
            }
        }
        if (visit(0,0)) return m;
    }
    return -1;
}

int main() {
    std::cout << solve() << '\n';
}
