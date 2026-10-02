'use client';

import { CalendarIcon, ChevronDownIcon } from 'lucide-react';

import { isRangePreset, RANGE_PRESETS, type RangePreset } from '@/components/dashboard/utils/range';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';

const PRESETS = Object.keys(RANGE_PRESETS).filter(isRangePreset);

export function RangeMenu({
  value,
  onChange,
}: {
  value: RangePreset;
  onChange: (preset: RangePreset) => void;
}) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant='surface'
            size='pill'
            className='max-narrow:w-10 max-narrow:px-0'
            aria-label={`Time range: ${RANGE_PRESETS[value].label}`}
          />
        }
      >
        <CalendarIcon aria-hidden />
        <span className='max-narrow:hidden'>{RANGE_PRESETS[value].label}</span>
        <ChevronDownIcon
          aria-hidden
          className='max-narrow:hidden'
        />
      </DropdownMenuTrigger>
      <DropdownMenuContent
        align='end'
        sideOffset={8}
        className='w-auto min-w-52.5 rounded-2xl bg-surf p-1.5 text-ink shadow-pop ring-line'
      >
        <DropdownMenuRadioGroup
          value={value}
          onValueChange={(next) => {
            if (isRangePreset(next)) onChange(next);
          }}
        >
          {PRESETS.map((preset) => (
            <DropdownMenuRadioItem
              key={preset}
              value={preset}
              closeOnClick
              className='rounded-[10px] py-2.5 pr-9 pl-3 text-base font-medium focus:bg-hover focus:text-ink focus:**:text-ink data-checked:font-semibold data-checked:text-pri data-checked:focus:text-pri data-checked:focus:**:text-pri [&_[data-slot=dropdown-menu-radio-item-indicator]]:right-3'
            >
              {RANGE_PRESETS[preset].label}
            </DropdownMenuRadioItem>
          ))}
        </DropdownMenuRadioGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
