#include <cstdlib>
#include <iostream>
#include <map>
#include <tuple>
using namespace std;
using i64 = long long;
map<tuple<int, bool, i64>, i64> memo;

i64 count(int level, bool second, i64 target) {
    // A(m+1) = A(m) B(m), B(m+1) = A(m) -B(m).
    if (!level) return target == 1;
    i64 shift = 1LL << (level/2);
    if (abs(target) > 4*shift) return 0;
    auto key = make_tuple(level, second, target);
    if (memo.count(key)) return memo.at(key);
    i64 right = second ? shift-target : target-shift;
    return memo[key] = count(level-1, false, target) + count(level-1, true, right);
}

i64 locate(i64 target, i64 rank) {
    int level = 0;
    while (count(level, false, target) < rank) ++level;
    i64 index = 0;
    bool second = false;
    for (; level > 0; --level) {
        i64 left = count(level-1, false, target);
        if (rank <= left) {
            second = false;
        } else {
            rank -= left;
            index += 1LL << (level-1);
            i64 shift = 1LL << (level/2);
            target = second ? shift-target : target-shift;
            second = true;
        }
    }
    return index;
}

int main() {
    i64 total = 0, a = 1, b = 1;
    for (int i = 2; i <= 45; ++i) {
        i64 next = a+b;
        a = b;
        b = next;
        total += locate(b, a);
    }
    cout << total << '\n';
}
