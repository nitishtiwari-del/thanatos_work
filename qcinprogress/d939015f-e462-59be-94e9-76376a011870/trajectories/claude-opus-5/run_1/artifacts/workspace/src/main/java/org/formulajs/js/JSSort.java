package org.formulajs.js;

import java.util.ArrayList;
import java.util.List;

/**
 * {@code Array.prototype.sort}: the TimSort V8 uses, ported from its {@code array-sort.tq} so that the order of
 * elements a comparator calls equal, and the order an inconsistent comparator produces, are the ones JavaScript gives.
 *
 * <p>Undefined values sort to the end without being passed to the comparator, as the specification requires.
 */
public final class JSSort {
  /** A comparator as {@code sort} uses it: the number ToNumber gives, with NaN taken as zero. */
  public interface Comparator {
    double compare(Object a, Object b);
  }

  private static final int MIN_GALLOP_WINS = 7;

  private final List<Object> work;
  private final Comparator comparator;
  private final ArrayList<Integer> pendingRunBases = new ArrayList<>();
  private final ArrayList<Integer> pendingRunLengths = new ArrayList<>();
  private int minGallop = MIN_GALLOP_WINS;
  private Object[] temp = new Object[0];

  private JSSort(List<Object> work, Comparator comparator) {
    this.work = work;
    this.comparator = comparator;
  }

  /** Sorts the elements of {@code items} in place. */
  public static void sort(List<Object> items, Comparator comparator) {
    ArrayList<Object> work = new ArrayList<>(items.size());
    int undefinedCount = 0;
    for (Object item : items) {
      if (item == Undefined.VALUE) {
        undefinedCount++;
      } else {
        work.add(item);
      }
    }
    new JSSort(work, comparator).run();
    for (int i = 0; i < work.size(); i++) {
      items.set(i, work.get(i));
    }
    for (int i = 0; i < undefinedCount; i++) {
      items.set(work.size() + i, Undefined.VALUE);
    }
  }

  private double compare(Object a, Object b) {
    double order = comparator.compare(a, b);
    return Double.isNaN(order) ? 0 : order;
  }

  private void run() {
    int length = work.size();
    if (length < 2) {
      return;
    }
    int remaining = length;
    int low = 0;
    int minRunLength = computeMinRunLength(remaining);
    while (remaining != 0) {
      int currentRunLength = countAndMakeRun(low, low + remaining);
      if (currentRunLength < minRunLength) {
        int forcedRunLength = Math.min(minRunLength, remaining);
        binaryInsertionSort(low, low + currentRunLength, low + forcedRunLength);
        currentRunLength = forcedRunLength;
      }
      pendingRunBases.add(low);
      pendingRunLengths.add(currentRunLength);
      mergeCollapse();
      low += currentRunLength;
      remaining -= currentRunLength;
    }
    mergeForceCollapse();
  }

  private static int computeMinRunLength(int nArg) {
    int n = nArg;
    int r = 0;
    while (n >= 64) {
      r |= n & 1;
      n >>= 1;
    }
    return n + r;
  }

  private int runs() {
    return pendingRunBases.size();
  }

  private int runBase(int index) {
    return pendingRunBases.get(index);
  }

  private int runLength(int index) {
    return pendingRunLengths.get(index);
  }

  private int countAndMakeRun(int lowArg, int high) {
    int low = lowArg + 1;
    if (low == high) {
      return 1;
    }
    int runLength = 2;
    Object elementLow = work.get(low);
    Object elementLowPred = work.get(low - 1);
    double order = compare(elementLow, elementLowPred);
    boolean isDescending = order < 0;
    Object previousElement = elementLow;
    for (int idx = low + 1; idx < high; ++idx) {
      Object currentElement = work.get(idx);
      order = compare(currentElement, previousElement);
      if (isDescending) {
        if (order >= 0) {
          break;
        }
      } else {
        if (order < 0) {
          break;
        }
      }
      previousElement = currentElement;
      ++runLength;
    }
    if (isDescending) {
      reverseRange(lowArg, lowArg + runLength);
    }
    return runLength;
  }

  private void reverseRange(int from, int to) {
    int low = from;
    int high = to - 1;
    while (low < high) {
      Object element = work.get(low);
      work.set(low++, work.get(high));
      work.set(high--, element);
    }
  }

  private void binaryInsertionSort(int low, int startArg, int high) {
    int start = low == startArg ? startArg + 1 : startArg;
    for (int i = start; i < high; ++i) {
      int left = low;
      int right = i;
      Object pivot = work.get(right);
      while (left < right) {
        int mid = left + ((right - left) >> 1);
        if (compare(pivot, work.get(mid)) < 0) {
          right = mid;
        } else {
          left = mid + 1;
        }
      }
      for (int j = i; j > left; --j) {
        work.set(j, work.get(j - 1));
      }
      work.set(left, pivot);
    }
  }

  /** True when run_length(n - 2) > run_length(n - 1) + run_length(n). */
  private boolean runInvariantEstablished(int n) {
    if (n < 2) {
      return true;
    }
    return runLength(n - 2) > runLength(n - 1) + runLength(n);
  }

  private void mergeCollapse() {
    while (runs() > 1) {
      int n = runs() - 2;
      if (!runInvariantEstablished(n + 1) || !runInvariantEstablished(n)) {
        if (runLength(n - 1) < runLength(n + 1)) {
          --n;
        }
        mergeAt(n);
      } else if (runLength(n) <= runLength(n + 1)) {
        mergeAt(n);
      } else {
        break;
      }
    }
  }

  private void mergeForceCollapse() {
    while (runs() > 1) {
      int n = runs() - 2;
      if (n > 0 && runLength(n - 1) < runLength(n + 1)) {
        --n;
      }
      mergeAt(n);
    }
  }

  private void mergeAt(int i) {
    int baseA = runBase(i);
    int lengthA = runLength(i);
    int baseB = runBase(i + 1);
    int lengthB = runLength(i + 1);

    pendingRunLengths.set(i, lengthA + lengthB);
    if (i == runs() - 3) {
      pendingRunBases.set(i + 1, runBase(i + 2));
      pendingRunLengths.set(i + 1, runLength(i + 2));
    }
    pendingRunBases.remove(runs() - 1);
    pendingRunLengths.remove(pendingRunLengths.size() - 1);

    Object keyRight = work.get(baseB);
    int k = gallopRight(work, keyRight, baseA, lengthA, 0);
    baseA += k;
    lengthA -= k;
    if (lengthA == 0) {
      return;
    }
    Object keyLeft = work.get(baseA + lengthA - 1);
    lengthB = gallopLeft(work, keyLeft, baseB, lengthB, lengthB - 1);
    if (lengthB == 0) {
      return;
    }
    if (lengthA <= lengthB) {
      mergeLow(baseA, lengthA, baseB, lengthB);
    } else {
      mergeHigh(baseA, lengthA, baseB, lengthB);
    }
  }

  /** The index where {@code key} should be inserted to keep the run sorted, before equal elements. */
  private int gallopLeft(List<Object> array, Object key, int base, int length, int hint) {
    int lastOfs = 0;
    int offset = 1;
    double order = compare(array.get(base + hint), key);
    if (order < 0) {
      int maxOfs = length - hint;
      while (offset < maxOfs) {
        order = compare(array.get(base + hint + offset), key);
        if (order >= 0) {
          break;
        }
        lastOfs = offset;
        offset = (offset << 1) + 1;
        if (offset <= 0) {
          offset = maxOfs;
        }
      }
      if (offset > maxOfs) {
        offset = maxOfs;
      }
      lastOfs += hint + 1;
      offset += hint;
    } else {
      int maxOfs = hint + 1;
      while (offset < maxOfs) {
        order = compare(array.get(base + hint - offset), key);
        if (order < 0) {
          break;
        }
        lastOfs = offset;
        offset = (offset << 1) + 1;
        if (offset <= 0) {
          offset = maxOfs;
        }
      }
      if (offset > maxOfs) {
        offset = maxOfs;
      }
      int temporary = lastOfs;
      lastOfs = hint - offset + 1;
      offset = hint - temporary;
    }
    while (lastOfs < offset) {
      int m = lastOfs + ((offset - lastOfs) >> 1);
      if (compare(array.get(base + m), key) < 0) {
        lastOfs = m + 1;
      } else {
        offset = m;
      }
    }
    return offset;
  }

  private int gallopLeft(Object[] array, Object key, int base, int length, int hint) {
    return gallopLeft(java.util.Arrays.asList(array), key, base, length, hint);
  }

  /** The index where {@code key} should be inserted to keep the run sorted, after equal elements. */
  private int gallopRight(List<Object> array, Object key, int base, int length, int hint) {
    int lastOfs = 0;
    int offset = 1;
    double order = compare(key, array.get(base + hint));
    if (order < 0) {
      int maxOfs = hint + 1;
      while (offset < maxOfs) {
        order = compare(key, array.get(base + hint - offset));
        if (order >= 0) {
          break;
        }
        lastOfs = offset;
        offset = (offset << 1) + 1;
        if (offset <= 0) {
          offset = maxOfs;
        }
      }
      if (offset > maxOfs) {
        offset = maxOfs;
      }
      int temporary = lastOfs;
      lastOfs = hint - offset + 1;
      offset = hint - temporary;
    } else {
      int maxOfs = length - hint;
      while (offset < maxOfs) {
        order = compare(key, array.get(base + hint + offset));
        if (order < 0) {
          break;
        }
        lastOfs = offset;
        offset = (offset << 1) + 1;
        if (offset <= 0) {
          offset = maxOfs;
        }
      }
      if (offset > maxOfs) {
        offset = maxOfs;
      }
      lastOfs += hint + 1;
      offset += hint;
    }
    while (lastOfs < offset) {
      int m = lastOfs + ((offset - lastOfs) >> 1);
      if (compare(key, array.get(base + m)) < 0) {
        offset = m;
      } else {
        lastOfs = m + 1;
      }
    }
    return offset;
  }

  private int gallopRight(Object[] array, Object key, int base, int length, int hint) {
    return gallopRight(java.util.Arrays.asList(array), key, base, length, hint);
  }

  private Object[] tempArray(int size) {
    if (temp.length < size) {
      temp = new Object[Math.max(size, 32)];
    }
    return temp;
  }

  private enum Exit { SUCCEED, COPY_OTHER }

  private void mergeLow(int baseA, int lengthAArg, int baseB, int lengthBArg) {
    int lengthA = lengthAArg;
    int lengthB = lengthBArg;
    Object[] tempArray = tempArray(lengthA);
    for (int i = 0; i < lengthA; i++) {
      tempArray[i] = work.get(baseA + i);
    }
    int dest = baseA;
    int cursorTemp = 0;
    int cursorB = baseB;
    work.set(dest++, work.get(cursorB++));

    Exit exit = Exit.SUCCEED;
    outer:
    {
      if (--lengthB == 0) {
        break outer;
      }
      if (lengthA == 1) {
        exit = Exit.COPY_OTHER;
        break outer;
      }
      int gallop = minGallop;
      while (true) {
        int nofWinsA = 0;
        int nofWinsB = 0;
        while (true) {
          double order = compare(work.get(cursorB), tempArray[cursorTemp]);
          if (order < 0) {
            work.set(dest++, work.get(cursorB++));
            ++nofWinsB;
            --lengthB;
            nofWinsA = 0;
            if (lengthB == 0) {
              break outer;
            }
            if (nofWinsB >= gallop) {
              break;
            }
          } else {
            work.set(dest++, tempArray[cursorTemp++]);
            ++nofWinsA;
            --lengthA;
            nofWinsB = 0;
            if (lengthA == 1) {
              exit = Exit.COPY_OTHER;
              break outer;
            }
            if (nofWinsA >= gallop) {
              break;
            }
          }
        }
        ++gallop;
        boolean firstIteration = true;
        while (nofWinsA >= MIN_GALLOP_WINS || nofWinsB >= MIN_GALLOP_WINS || firstIteration) {
          firstIteration = false;
          gallop = Math.max(1, gallop - 1);
          minGallop = gallop;
          nofWinsA = gallopRight(tempArray, work.get(cursorB), cursorTemp, lengthA, 0);
          if (nofWinsA > 0) {
            for (int i = 0; i < nofWinsA; i++) {
              work.set(dest + i, tempArray[cursorTemp + i]);
            }
            dest += nofWinsA;
            cursorTemp += nofWinsA;
            lengthA -= nofWinsA;
            if (lengthA == 1) {
              exit = Exit.COPY_OTHER;
              break outer;
            }
            if (lengthA == 0) {
              break outer;
            }
          }
          work.set(dest++, work.get(cursorB++));
          if (--lengthB == 0) {
            break outer;
          }
          nofWinsB = gallopLeft(work, tempArray[cursorTemp], cursorB, lengthB, 0);
          if (nofWinsB > 0) {
            for (int i = 0; i < nofWinsB; i++) {
              work.set(dest + i, work.get(cursorB + i));
            }
            dest += nofWinsB;
            cursorB += nofWinsB;
            lengthB -= nofWinsB;
            if (lengthB == 0) {
              break outer;
            }
          }
          work.set(dest++, tempArray[cursorTemp++]);
          if (--lengthA == 1) {
            exit = Exit.COPY_OTHER;
            break outer;
          }
        }
        ++gallop;
        minGallop = gallop;
      }
    }
    if (exit == Exit.SUCCEED) {
      for (int i = 0; i < lengthA; i++) {
        work.set(dest + i, tempArray[cursorTemp + i]);
      }
    } else {
      for (int i = 0; i < lengthB; i++) {
        work.set(dest + i, work.get(cursorB + i));
      }
      work.set(dest + lengthB, tempArray[cursorTemp]);
    }
  }

  private void mergeHigh(int baseA, int lengthAArg, int baseB, int lengthBArg) {
    int lengthA = lengthAArg;
    int lengthB = lengthBArg;
    Object[] tempArray = tempArray(lengthB);
    for (int i = 0; i < lengthB; i++) {
      tempArray[i] = work.get(baseB + i);
    }
    int dest = baseB + lengthB - 1;
    int cursorTemp = lengthB - 1;
    int cursorA = baseA + lengthA - 1;
    work.set(dest--, work.get(cursorA--));

    Exit exit = Exit.SUCCEED;
    outer:
    {
      if (--lengthA == 0) {
        break outer;
      }
      if (lengthB == 1) {
        exit = Exit.COPY_OTHER;
        break outer;
      }
      int gallop = minGallop;
      while (true) {
        int nofWinsA = 0;
        int nofWinsB = 0;
        while (true) {
          double order = compare(tempArray[cursorTemp], work.get(cursorA));
          if (order < 0) {
            work.set(dest--, work.get(cursorA--));
            ++nofWinsA;
            --lengthA;
            nofWinsB = 0;
            if (lengthA == 0) {
              break outer;
            }
            if (nofWinsA >= gallop) {
              break;
            }
          } else {
            work.set(dest--, tempArray[cursorTemp--]);
            ++nofWinsB;
            --lengthB;
            nofWinsA = 0;
            if (lengthB == 1) {
              exit = Exit.COPY_OTHER;
              break outer;
            }
            if (nofWinsB >= gallop) {
              break;
            }
          }
        }
        ++gallop;
        boolean firstIteration = true;
        while (nofWinsA >= MIN_GALLOP_WINS || nofWinsB >= MIN_GALLOP_WINS || firstIteration) {
          firstIteration = false;
          gallop = Math.max(1, gallop - 1);
          minGallop = gallop;
          int k = gallopRight(work, tempArray[cursorTemp], baseA, lengthA, lengthA - 1);
          nofWinsA = lengthA - k;
          if (nofWinsA > 0) {
            dest -= nofWinsA;
            cursorA -= nofWinsA;
            for (int i = 0; i < nofWinsA; i++) {
              work.set(dest + 1 + i, work.get(cursorA + 1 + i));
            }
            lengthA -= nofWinsA;
            if (lengthA == 0) {
              break outer;
            }
          }
          work.set(dest--, tempArray[cursorTemp--]);
          if (--lengthB == 1) {
            exit = Exit.COPY_OTHER;
            break outer;
          }
          k = gallopLeft(tempArray, work.get(cursorA), 0, lengthB, lengthB - 1);
          nofWinsB = lengthB - k;
          if (nofWinsB > 0) {
            dest -= nofWinsB;
            cursorTemp -= nofWinsB;
            for (int i = 0; i < nofWinsB; i++) {
              work.set(dest + 1 + i, tempArray[cursorTemp + 1 + i]);
            }
            lengthB -= nofWinsB;
            if (lengthB == 1) {
              exit = Exit.COPY_OTHER;
              break outer;
            }
          }
          work.set(dest--, work.get(cursorA--));
          if (--lengthA == 0) {
            break outer;
          }
        }
        ++gallop;
        minGallop = gallop;
      }
    }
    if (exit == Exit.SUCCEED) {
      if (lengthB > 0) {
        for (int i = 0; i < lengthB; i++) {
          work.set(dest - (lengthB - 1) + i, tempArray[i]);
        }
      }
    } else {
      dest -= lengthA - 1;
      cursorA -= lengthA - 1;
      for (int i = 0; i < lengthA; i++) {
        work.set(dest + i, work.get(cursorA + i));
      }
      work.set(dest - 1, tempArray[cursorTemp]);
    }
  }
}
