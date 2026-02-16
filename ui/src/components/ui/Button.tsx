import React from 'react'

type Props = React.ButtonHTMLAttributes<HTMLButtonElement> & { variant?: 'primary'|'ghost' }

export const Button: React.FC<Props> = ({variant='primary', className='', children, ...rest})=>{
  const base = 'px-3 py-1.5 rounded-md text-sm'
  const cls = variant==='primary' ? `bg-sky-600 text-white ${base}` : `bg-transparent text-slate-700 border ${base}`
  return <button className={`${cls} ${className}`} {...rest}>{children}</button>
}

export default Button
