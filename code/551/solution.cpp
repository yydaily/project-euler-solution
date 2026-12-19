#include <iostream>
#include <vector>
#include <unordered_map>

struct Jump {
    long long end, count;
    Jump(long long value, long long steps) {
        end = value;
        count = steps;
    }
};

std::unordered_map<long long, Jump> memo;

Jump jump(long long scale, int level, int prefix, long long offset) {
    if (scale == 1) return Jump(prefix, 1);
    // The offset at entry and the prefix digit sum are both below 256.
    long long key = ((level*256+prefix)*256)+offset;
    auto it = memo.find(key);
    if (it != memo.end()) return it->second;
    long long unit = scale/10, count = 0;
    while (offset < scale) {
        int digit = (int)(offset/unit);
        Jump part = jump(unit, level-1, prefix+digit, offset%unit);
        offset = digit*unit+part.end;
        count += part.count;
    }
    Jump result = Jump(offset, count);
    memo.emplace(key, result);
    return result;
}

long long solve(long long n) {
    long long value = 1, left = n-1, scale = 100000000000000000LL;
    int level = 17;
    while (left > 0) {
        long long high = value/scale;
        int sum = 0;
        for (long long x = high; x > 0; x /= 10) sum += (int)(x%10);
        Jump step = jump(scale, level, sum, value%scale);
        if (step.count <= left) {
            value = high*scale+step.end;
            left -= step.count;
        } else {
            scale /= 10;
            --level;
        }
    }
    return value;
}

int main() {
    std::cout << solve(1000000000000000LL) << '\n';
}
